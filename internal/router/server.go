package router

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"codexrouter/internal/api"
	"codexrouter/internal/platform"
)

// Options 定义 API、凭据和可替换静态目录的边界。
type Options struct {
	// Store 提供配置与绑定的原子持久化。
	Store Persistence
	// Credentials 提供平台安全凭据存储。
	Credentials platform.Credentials
	// Authority 指定精确的 loopback Host 和端口。
	Authority string
	// DevOrigin 显式允许固定 Vite 开发源。
	DevOrigin string
	// UIDir 指定独立构建的静态文件目录。
	UIDir string
}

// Server 在同一 loopback 地址提供互相隔离的管理与推理入口。
type Server struct {
	state           *state                     // 配置和绑定。
	creds           platform.Credentials       // 平台安全凭据。
	authority       string                     // 精确监听地址。
	origins         map[string]bool            // 明确允许的同源或开发源。
	ui              http.Handler               // 独立静态目录。
	uiRoot          *os.Root                   // 静态目录句柄，退出时释放。
	active          atomic.Int64               // 转发中的请求数。
	mu              sync.Mutex                 // 诊断、认证和连接池保护。
	bootstrap       string                     // 单次引导值摘要。
	bootstrapExpiry time.Time                  // 引导有效期。
	session         string                     // 单浏览器管理会话摘要。
	csrf            string                     // 当前会话防伪值。
	sessionExpiry   time.Time                  // 会话期限。
	diagnostics     []api.Diagnostic           // 有界脱敏事件。
	upstreams       api.UpstreamStates         // 最近已知结果。
	clients         map[api.Route]*http.Client // 按线路分离连接池。
	clientConfig    api.Config                 // 池使用的超时配置。
	ctx             context.Context            // 服务退出取消信号。
	cancel          context.CancelFunc         // 中断剩余流。
}

// New 加载持久状态；存储或凭据失败时拒绝启动。
func New(o Options) (*Server, error) {
	if o.Credentials == nil || o.Store == nil {
		return nil, errors.New("缺少存储或凭据后端")
	}
	st, err := loadState(o.Store)
	if err != nil {
		return nil, err
	}
	if _, err = o.Credentials.Get("control"); errors.Is(err, platform.ErrNotFound) {
		err = o.Credentials.Set("control", randomToken())
	}
	if err != nil {
		return nil, errors.New("本地控制凭据不可用")
	}
	s := &Server{state: st, creds: o.Credentials, authority: o.Authority, origins: map[string]bool{"http://" + o.Authority: true}, clients: make(map[api.Route]*http.Client), diagnostics: []api.Diagnostic{}, upstreams: api.UpstreamStates{Official: api.UpstreamStatus{Result: "unverified"}, Company: api.UpstreamStatus{Result: "unverified"}}}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	if o.DevOrigin != "" {
		if o.DevOrigin != "http://127.0.0.1:18789" {
			s.cancel()
			return nil, errors.New("开发源仅支持 http://127.0.0.1:18789")
		}
		s.origins[o.DevOrigin] = true
	}
	if o.UIDir != "" {
		s.ui, s.uiRoot, err = openStaticHandler(o.UIDir)
		if err != nil {
			s.cancel()
			return nil, err
		}
	}
	return s, nil
}

func randomToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("系统随机源不可用")
	}
	return hex.EncodeToString(b[:])
}
func digest(v string) string { d := sha256.Sum256([]byte(v)); return hex.EncodeToString(d[:]) }
func equal(a, b string) bool {
	return len(a) > 0 && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// Bootstrap 创建五分钟有效的单次浏览器引导值，不写入日志。
func (s *Server) Bootstrap() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := randomToken()
	s.bootstrap = digest(v)
	s.bootstrapExpiry = time.Now().Add(5 * time.Minute)
	return v
}

// Close 中断转发并回收空闲连接，供限时排空失败后调用。
func (s *Server) Close() {
	s.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.clients {
		c.CloseIdleConnections()
	}
	if s.uiRoot != nil {
		_ = s.uiRoot.Close()
		s.uiRoot = nil
	}
}

func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code, message string) {
	respond(w, status, api.ErrorResponse{Error: api.ErrorDetail{Code: code, Message: message}})
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, 415, "INVALID_INPUT", "请使用 application/json")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		fail(w, 400, "INVALID_INPUT", "JSON 格式、字段或大小无效")
		return false
	}
	if d.Decode(new(any)) != io.EOF {
		fail(w, 400, "INVALID_INPUT", "仅允许一个 JSON 对象")
		return false
	}
	return true
}

// ServeHTTP 不开放 CORS，不信任 Forwarded 或 X-Forwarded-*。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'")
	if r.Host != s.authority {
		fail(w, 403, "INVALID_HOST", "Host 不在允许列表")
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && !s.origins[origin] {
		fail(w, 403, "INVALID_ORIGIN", "拒绝外站请求")
		return
	}
	if r.URL.RawQuery != "" && strings.HasPrefix(r.URL.Path, "/api/") {
		fail(w, 400, "INVALID_INPUT", "管理接口不接受查询参数")
		return
	}
	if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
		respond(w, 200, map[string]string{"status": "ok"})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		s.manage(w, r)
		return
	}
	if r.URL.Path == "/responses" || r.URL.Path == "/responses/compact" || r.URL.Path == "/models" {
		s.forward(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/") {
		fail(w, 404, "INVALID_PATH", "连接基址应为本机根地址，不附加 /v1")
		return
	}
	if s.ui != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		s.ui.ServeHTTP(w, r)
		return
	}
	fail(w, 404, "NOT_FOUND", "未找到接口或未启用前端目录")
}

func (s *Server) authenticated(r *http.Request) (string, bool) {
	c, e := r.Cookie("codexrouter_session")
	if e != nil {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.csrf, time.Now().Before(s.sessionExpiry) && equal(s.session, digest(c.Value))
}

func (s *Server) manage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/auth/exchange" && r.Method == http.MethodPost {
		if !s.origins[r.Header.Get("Origin")] {
			fail(w, 403, "INVALID_ORIGIN", "引导认证需要明确的同源 Origin")
			return
		}
		var in api.AuthInput
		if !decode(w, r, &in) {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if time.Now().After(s.bootstrapExpiry) || !equal(s.bootstrap, digest(in.Token)) {
			fail(w, 401, "AUTH_REQUIRED", "引导链接无效或已使用，请从程序重新打开页面")
			return
		}
		s.bootstrap = ""
		token := randomToken()
		s.session = digest(token)
		s.csrf = randomToken()
		s.sessionExpiry = time.Now().Add(8 * time.Hour)
		http.SetCookie(w, &http.Cookie{Name: "codexrouter_session", Value: token, Path: "/api/v1/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 8 * 3600})
		respond(w, 200, api.AuthSession{CSRFToken: s.csrf})
		return
	}
	csrf, ok := s.authenticated(r)
	if !ok {
		fail(w, 401, "AUTH_REQUIRED", "管理认证已失效，请从程序重新打开页面")
		return
	}
	if r.Method != http.MethodGet && (!s.origins[r.Header.Get("Origin")] || !equal(csrf, r.Header.Get("X-CSRF-Token"))) {
		fail(w, 403, "CSRF_REQUIRED", "写操作需要同源 Origin 与 CSRF 凭据")
		return
	}
	switch r.URL.Path {
	case "/api/v1/auth/session":
		if r.Method == http.MethodGet {
			respond(w, 200, api.AuthSession{CSRFToken: csrf})
			return
		}
	case "/api/v1/capabilities":
		if r.Method == http.MethodGet {
			respond(w, 200, api.Capabilities{APIVersion: "1.0", ProtocolStatus: "experimental", Transports: []string{"http-sse"}})
			return
		}
	case "/api/v1/status":
		if r.Method == http.MethodGet {
			s.mu.Lock()
			u := s.upstreams
			s.mu.Unlock()
			respond(w, 200, api.Status{Local: "running", ActiveRequests: int(s.active.Load()), Upstreams: u})
			return
		}
	case "/api/v1/config":
		if r.Method == http.MethodGet {
			respond(w, 200, s.state.config())
			return
		}
		if r.Method == http.MethodPut {
			var c api.Config
			if !decode(w, r, &c) {
				return
			}
			if err := s.state.saveConfig(c); err != nil {
				fail(w, 409, "CONFIG_SAVE_FAILED", safeConfigError(err))
				return
			}
			respond(w, 200, s.state.config())
			return
		}
	case "/api/v1/credentials":
		if r.Method == http.MethodPut {
			var in api.CredentialInput
			if !decode(w, r, &in) {
				return
			}
			if len(in.Key) < 1 || len(in.Key) > 2560 || strings.ContainsAny(in.Key, "\r\n\x00") {
				fail(w, 400, "INVALID_INPUT", "密钥须为 1 至 2560 字节且不含控制换行")
				return
			}
			if err := s.creds.Set("company", in.Key); err != nil {
				fail(w, 503, "CREDENTIAL_UNAVAILABLE", "Credential Manager 写入失败")
				return
			}
		}
		if r.Method == http.MethodDelete {
			if err := s.creds.Delete("company"); err != nil && !errors.Is(err, platform.ErrNotFound) {
				fail(w, 503, "CREDENTIAL_UNAVAILABLE", "Credential Manager 删除失败")
				return
			}
		}
		if r.Method == http.MethodGet || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			v, e := s.creds.Get("company")
			if e != nil && !errors.Is(e, platform.ErrNotFound) {
				fail(w, 503, "CREDENTIAL_UNAVAILABLE", "Credential Manager 读取失败")
				return
			}
			respond(w, 200, api.CredentialStatus{CompanyKeyConfigured: e == nil && v != ""})
			return
		}
	case "/api/v1/sessions":
		if r.Method == http.MethodGet {
			respond(w, 200, s.state.sessions())
			return
		}
	case "/api/v1/sessions/register":
		if r.Method == http.MethodPost {
			var in api.RegisterInput
			if !decode(w, r, &in) {
				return
			}
			b, e := s.state.register(in)
			if e != nil {
				fail(w, 409, e.Error(), "首次登记失败；请检查待登记项、线路配置及存储")
				return
			}
			respond(w, 200, b)
			return
		}
	case "/api/v1/diagnostics":
		if r.Method == http.MethodGet {
			s.mu.Lock()
			items := append([]api.Diagnostic{}, s.diagnostics...)
			s.mu.Unlock()
			respond(w, 200, api.Diagnostics{Items: items})
			return
		}
	default:
		fail(w, 404, "NOT_FOUND", "未知管理接口")
		return
	}
	fail(w, 405, "METHOD_NOT_ALLOWED", "该接口不支持此方法")
}

func safeConfigError(err error) string {
	if strings.Contains(err.Error(), "上游") || strings.Contains(err.Error(), "超时") || strings.Contains(err.Error(), "并发") || strings.Contains(err.Error(), "配置版本") || strings.Contains(err.Error(), "默认线路") {
		return err.Error()
	}
	return "配置持久化失败，原配置仍有效"
}

func (s *Server) record(route api.Route, code string, success bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	result := "failure"
	if success {
		result = "success"
	}
	u := api.UpstreamStatus{Result: result, CheckedAt: now, Code: code}
	if route == api.RouteCompany {
		s.upstreams.Company = u
	} else {
		s.upstreams.Official = u
	}
	s.diagnostics = append(s.diagnostics, api.Diagnostic{Time: now, Code: code, Route: route})
	if len(s.diagnostics) > 200 {
		s.diagnostics = s.diagnostics[len(s.diagnostics)-200:]
	}
}

// HTTPServer 返回无短总写超时的 HTTP 宿主，流内单独设置截止时间。
func HTTPServer(address string, handler http.Handler) *http.Server {
	return &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10, ErrorLog: log.New(io.Discard, "", 0)}
}

func openStaticHandler(dir string) (http.Handler, *os.Root, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil, err
	}
	if f, e := root.Open("index.html"); e != nil {
		root.Close()
		return nil, nil, errors.New("前端目录缺少 index.html")
	} else {
		f.Close()
	}
	// os.Root 阻止绝对路径、父路径与符号链接逃逸，不使用 SPA 兜底吞掉 API 404。
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if strings.ContainsAny(name, "\\\x00") || strings.Contains(name, "..") || strings.HasPrefix(name, ".") {
			http.NotFound(w, r)
			return
		}
		f, e := root.Open(name)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, name, info.ModTime(), f)
	}), root, nil
}
