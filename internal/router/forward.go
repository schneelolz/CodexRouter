package router

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"codexrouter/internal/api"
)

type threadEvidence struct {
	ThreadID  string `json:"thread_id"`
	SessionID string `json:"session_id"`
	History   string `json:"history_initialization"`
	Parent    string `json:"forked_from_thread_id"`
}

// 新建标记在后续轮次也会重复；只有尚无生成历史的请求才可用于首次自动分配。
func hasFreshInput(body []byte) bool {
	var request map[string]json.RawMessage
	if json.Unmarshal(body, &request) != nil {
		return false
	}
	for _, name := range []string{"previous_response_id", "conversation"} {
		if v := request[name]; len(v) > 0 && string(v) != "null" && string(v) != `""` {
			return false
		}
	}
	var input []map[string]json.RawMessage
	if json.Unmarshal(request["input"], &input) != nil || len(input) == 0 {
		return false
	}
	users := 0
	for _, item := range input {
		var kind, role string
		_ = json.Unmarshal(item["type"], &kind)
		_ = json.Unmarshal(item["role"], &role)
		if kind == "additional_tools" && role == "developer" {
			continue
		}
		if kind != "" && kind != "message" {
			return false
		}
		if role != "user" && role != "developer" && role != "system" {
			return false
		}
		if role == "user" {
			users++
		}
	}
	return users >= 1
}

func identity(r *http.Request) (threadEvidence, error) {
	var e threadEvidence
	for _, name := range []string{"Thread-Id", "Session-Id", "X-Codex-Turn-Metadata"} {
		if len(r.Header.Values(name)) > 1 {
			return e, errors.New("SESSION_ID_CONFLICT")
		}
	}
	id := r.Header.Get("Thread-Id")
	if !validID(id) {
		return e, errors.New("SESSION_ID_REQUIRED")
	}
	e.ThreadID = id
	if v := r.Header.Get("Session-Id"); v != "" && v != id {
		return e, errors.New("SESSION_ID_CONFLICT")
	}
	if raw := r.Header.Get("X-Codex-Turn-Metadata"); raw != "" {
		if len(raw) > 8192 || json.Unmarshal([]byte(raw), &e) != nil {
			return e, errors.New("SESSION_METADATA_INVALID")
		}
		if e.ThreadID != id || (e.SessionID != "" && e.SessionID != id) || (e.Parent != "" && !validID(e.Parent)) {
			return e, errors.New("SESSION_ID_CONFLICT")
		}
	}
	return e, nil
}

func (s *state) resolveEvidence(e threadEvidence) (api.Route, error) {
	s.mu.Lock()
	if b, ok := s.disk.Bindings[e.ThreadID]; ok {
		s.mu.Unlock()
		return b.Route, nil
	}
	var route api.Route
	if e.History == "new" && e.Parent == "" {
		route = s.disk.Config.DefaultRoute
	}
	if e.History == "cold_fork" && e.Parent != "" {
		if parent, ok := s.disk.Bindings[e.Parent]; ok {
			route = parent.Route
		}
	}
	if route != "" {
		if len(s.disk.Bindings) >= 10000 {
			s.mu.Unlock()
			return "", errors.New("BINDING_LIMIT")
		}
		if route == api.RouteCompany && s.disk.Config.CompanyURL == "" {
			s.mu.Unlock()
			return "", errors.New("UPSTREAM_NOT_CONFIGURED")
		}
		next := s.disk
		next.Bindings = make(map[string]api.Binding, len(s.disk.Bindings)+1)
		for k, v := range s.disk.Bindings {
			next.Bindings[k] = v
		}
		next.Bindings[e.ThreadID] = api.Binding{ID: e.ThreadID, Route: route, CreatedAt: time.Now().UTC().Format(time.RFC3339)}
		next.Config.UpstreamsLocked = true
		if err := s.store.Write("state.json", next); err != nil {
			s.mu.Unlock()
			return "", errors.New("STORAGE_WRITE_FAILED")
		}
		s.disk = next
		delete(s.pending, e.ThreadID)
		s.mu.Unlock()
		return route, nil
	}
	s.mu.Unlock()
	return s.resolve(e.ThreadID)
}

func (s *Server) client(route api.Route, c api.Config) *http.Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.ConnectTimeoutMS != s.clientConfig.ConnectTimeoutMS || c.HeaderTimeoutMS != s.clientConfig.HeaderTimeoutMS {
		for _, old := range s.clients {
			old.CloseIdleConnections()
		}
		s.clients = make(map[api.Route]*http.Client)
		s.clientConfig = c
	}
	if client, ok := s.clients[route]; ok {
		return client
	}
	tr := &http.Transport{
		Proxy:                  nil,
		DialContext:            (&net.Dialer{Timeout: time.Duration(c.ConnectTimeoutMS) * time.Millisecond, KeepAlive: 30 * time.Second}).DialContext,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout:    time.Duration(c.ConnectTimeoutMS) * time.Millisecond,
		ResponseHeaderTimeout:  time.Duration(c.HeaderTimeoutMS) * time.Millisecond,
		ExpectContinueTimeout:  time.Second,
		MaxResponseHeaderBytes: 64 << 10,
		MaxIdleConns:           32, MaxIdleConnsPerHost: 16, MaxConnsPerHost: 128, IdleConnTimeout: 60 * time.Second,
		DisableCompression: true,
		ForceAttemptHTTP2:  true,
	}
	client := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	s.clients[route] = client
	return client
}

func (s *Server) forward(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/responses" && r.Method == http.MethodGet && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		// 已验证 CLI 在 426 后自行改用 SSE；不将握手标识当作后续所有 WS 帧的身份。
		fail(w, http.StatusUpgradeRequired, "WEBSOCKET_UNSUPPORTED", "此构建仅支持 HTTP/SSE，客户端须自行选择兼容传输")
		return
	}
	if r.URL.Path == "/models" {
		if r.Method != http.MethodGet {
			fail(w, 405, "METHOD_NOT_ALLOWED", "模型列表仅支持 GET")
			return
		}
	} else if r.Method != http.MethodPost {
		fail(w, 405, "METHOD_NOT_ALLOWED", "推理入口仅支持 POST")
		return
	}
	if r.URL.IsAbs() || r.URL.Opaque != "" {
		fail(w, 400, "INVALID_PATH", "不接受绝对目标地址")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		fail(w, 400, "INVALID_INPUT", "查询无效")
		return
	}
	for key := range q {
		if r.URL.Path != "/models" || key != "client_version" {
			fail(w, 400, "INVALID_INPUT", "该查询参数不受支持")
			return
		}
	}
	cfg := s.state.config()
	if s.active.Add(1) > int64(cfg.MaxConcurrent) {
		s.active.Add(-1)
		fail(w, 429, "CONCURRENCY_LIMIT", "转发并发已达上限")
		return
	}
	defer s.active.Add(-1)
	var route api.Route
	var originalBody []byte
	if r.URL.Path == "/models" {
		// 全局模型目录不携带可靠会话证据，仅返回官方目录，绝不据默认值发送到公司。
		route = api.RouteOfficial
	} else {
		e, eerr := identity(r)
		if eerr != nil {
			fail(w, 400, eerr.Error(), "缺少可靠且一致的 thread-id 与元数据")
			return
		}
		// 身份检查后有界读取原始请求，只检查首次证据，转发仍使用完全相同的字节。
		if r.URL.Path == "/responses" && e.History == "new" {
			s.state.mu.Lock()
			_, bound := s.state.disk.Bindings[e.ThreadID]
			s.state.mu.Unlock()
			if !bound {
				controller := http.NewResponseController(w)
				_ = controller.SetReadDeadline(time.Now().Add(time.Duration(cfg.IdleTimeoutMS) * time.Millisecond))
				originalBody, err = io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
				_ = controller.SetReadDeadline(time.Time{})
				if err != nil {
					fail(w, 413, "REQUEST_BODY_INVALID", "首次请求读取失败或超过 16 MiB")
					return
				}
				if !hasFreshInput(originalBody) {
					e.History = "unproven"
				}
			}
		}
		if r.URL.Path != "/responses" && e.History == "new" {
			e.History = "unproven"
		}
		route, err = s.state.resolveEvidence(e)
		if err != nil {
			fail(w, 409, err.Error(), "会话未转发；请在页面确认线路后由客户端重试")
			return
		}
		cfg = s.state.config()
	}
	base := cfg.OfficialURL
	if route == api.RouteCompany {
		base = cfg.CompanyURL
	}
	if base == "" {
		fail(w, 503, "UPSTREAM_NOT_CONFIGURED", "线路未配置")
		return
	}
	target, err := url.Parse(strings.TrimRight(base, "/") + r.URL.Path)
	if err != nil {
		fail(w, 500, "INVALID_CONFIG", "上游地址无效")
		return
	}
	target.RawQuery = r.URL.RawQuery
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	// 只用单次不可回放的 Body；不设置 GetBody，不使用 ReverseProxy 的重试机制。
	body := http.MaxBytesReader(w, r.Body, 16<<20)
	if originalBody != nil {
		body = http.MaxBytesReader(w, io.NopCloser(bytes.NewReader(originalBody)), 16<<20)
	}
	up, err := http.NewRequestWithContext(ctx, r.Method, target.String(), body)
	if err != nil {
		fail(w, 500, "REQUEST_FAILED", "构造转发失败")
		return
	}
	up.GetBody = nil
	up.ContentLength = -1
	if r.Method == http.MethodGet {
		up.Body = nil
		up.ContentLength = 0
	}
	up.Header.Set("User-Agent", "CodexRouter/0.1")
	for _, name := range []string{"Content-Type", "Accept"} {
		if v := r.Header.Get(name); v != "" {
			up.Header.Set(name, v)
		}
	}
	if route == api.RouteCompany {
		key, e := s.creds.Get("company")
		if e != nil || key == "" {
			s.record(route, "CREDENTIAL_UNAVAILABLE", false)
			fail(w, 503, "CREDENTIAL_UNAVAILABLE", "公司凭据不可用")
			return
		}
		up.Header.Set("Authorization", "Bearer "+key)
	} else {
		for _, name := range []string{"Authorization", "Chatgpt-Account-Id", "Openai-Organization", "Openai-Project", "Openai-Beta", "Originator", "Thread-Id", "Session-Id", "X-Codex-Turn-Metadata", "X-Codex-Turn-State", "X-Codex-Beta-Features", "Version"} {
			if v := r.Header.Get(name); v != "" {
				up.Header.Set(name, v)
			}
		}
	}
	controller := http.NewResponseController(w)
	// 同时限制向上游上传时客户端停滞，避免头超时前慢正文无限占用。
	_ = controller.SetReadDeadline(time.Now().Add(time.Duration(cfg.IdleTimeoutMS) * time.Millisecond))
	resp, err := s.client(route, cfg).Do(up)
	_ = controller.SetReadDeadline(time.Time{})
	if err != nil {
		s.record(route, networkCode(err), false)
		fail(w, 502, networkCode(err), "上游请求失败；未重放或切换线路")
		return
	}
	defer resp.Body.Close()
	for _, name := range []string{"Content-Type", "Cache-Control", "Retry-After", "X-Request-Id"} {
		if v := resp.Header.Get(name); v != "" {
			w.Header().Set(name, v)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	_ = controller.SetWriteDeadline(time.Now().Add(time.Duration(cfg.WriteTimeoutMS) * time.Millisecond))
	w.WriteHeader(resp.StatusCode)
	if err = controller.Flush(); err != nil {
		s.record(route, "CLIENT_WRITE_FAILED", false)
		return
	}
	buf := make([]byte, 32<<10)
	for {
		// 计时器只覆盖本次上游 Read；客户端背压有独立的写截止时间。
		timer := time.AfterFunc(time.Duration(cfg.IdleTimeoutMS)*time.Millisecond, cancel)
		n, re := resp.Body.Read(buf)
		stopped := timer.Stop()
		if n > 0 {
			_ = controller.SetWriteDeadline(time.Now().Add(time.Duration(cfg.WriteTimeoutMS) * time.Millisecond))
			if _, err = w.Write(buf[:n]); err != nil {
				s.record(route, "CLIENT_WRITE_FAILED", false)
				return
			}
			if err = controller.Flush(); err != nil {
				s.record(route, "CLIENT_WRITE_FAILED", false)
				return
			}
		}
		if re != nil {
			if re == io.EOF && stopped {
				s.record(route, fmt.Sprintf("HTTP_%d", resp.StatusCode), resp.StatusCode >= 200 && resp.StatusCode < 300)
				return
			}
			code := "STREAM_INTERRUPTED"
			if !stopped {
				code = "STREAM_IDLE_TIMEOUT"
			}
			s.record(route, code, false)
			// 中断 HTTP 流而非伪造成功 EOF/完成事件，宿主会关闭 H1 或重置 H2。
			panic(http.ErrAbortHandler)
		}
	}
}

func networkCode(err error) string {
	if errors.Is(err, context.Canceled) {
		return "REQUEST_CANCELED"
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return "UPSTREAM_DNS_FAILED"
	}
	var cert *tls.CertificateVerificationError
	if errors.As(err, &cert) {
		return "UPSTREAM_TLS_FAILED"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "UPSTREAM_TIMEOUT"
	}
	return "UPSTREAM_UNREACHABLE"
}
