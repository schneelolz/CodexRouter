// Package router 提供与前端构建无关的路由及管理服务。
package router

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"codexrouter/internal/api"
	"codexrouter/internal/store"
)

// Persistence 隔离版本化状态的原子存储。
type Persistence interface {
	Read(string, any) error
	Write(string, any) error
}

type diskState struct {
	Version  int                    `json:"version"`
	Config   api.Config             `json:"config"`
	Bindings map[string]api.Binding `json:"bindings"`
}

type state struct {
	mu      sync.Mutex // 串行化绑定和配置，写盘成功后才发布。
	disk    diskState
	store   Persistence
	pending map[string]api.PendingSession
}

// DefaultConfig 返回保守的首次运行配置，不启用公司上游。
func DefaultConfig() api.Config {
	return api.Config{Version: 1, DefaultRoute: api.RouteOfficial, OfficialURL: "https://chatgpt.com/backend-api/codex", ConnectTimeoutMS: 10000, HeaderTimeoutMS: 30000, IdleTimeoutMS: 120000, WriteTimeoutMS: 30000, MaxConcurrent: 16}
}

func validRoute(r api.Route) bool { return r == api.RouteOfficial || r == api.RouteCompany }

func validateConfig(c api.Config) error {
	if c.Version != 1 || !validRoute(c.DefaultRoute) {
		return errors.New("配置版本或默认线路无效")
	}
	for _, raw := range []string{c.OfficialURL, c.CompanyURL} {
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || strings.Contains(u.Path, "..") || strings.ContainsAny(raw, "\r\n\\") {
			return errors.New("上游地址必须是不含凭据、查询和片段的 HTTP(S) 基址")
		}
		if u.Scheme != "https" && u.Scheme != "http" {
			return errors.New("上游仅支持 HTTP(S)")
		}
		if u.Scheme == "http" {
			ip := net.ParseIP(u.Hostname())
			if ip == nil || !(ip.IsLoopback() || ip.IsPrivate()) {
				return errors.New("HTTP 上游仅允许明确的内网或 loopback IP")
			}
		}
	}
	if c.OfficialURL == "" || (c.DefaultRoute == api.RouteCompany && c.CompanyURL == "") {
		return errors.New("所选默认线路缺少上游地址")
	}
	for _, n := range []int{c.ConnectTimeoutMS, c.HeaderTimeoutMS, c.WriteTimeoutMS} {
		if n < 100 || n > 300000 {
			return errors.New("连接、响应头与写超时须在 100 至 300000 毫秒之间")
		}
	}
	if c.IdleTimeoutMS < 100 || c.IdleTimeoutMS > 3600000 {
		return errors.New("流空闲超时须在 100 至 3600000 毫秒之间")
	}
	if c.MaxConcurrent < 1 || c.MaxConcurrent > 128 {
		return errors.New("并发数须在 1 至 128 之间")
	}
	return nil
}

func loadState(p Persistence) (*state, error) {
	s := &state{store: p, pending: make(map[string]api.PendingSession)}
	err := p.Read("state.json", &s.disk)
	if errors.Is(err, store.ErrNotFound) {
		s.disk = diskState{Version: 1, Config: DefaultConfig(), Bindings: make(map[string]api.Binding)}
		if err = p.Write("state.json", s.disk); err != nil {
			return nil, fmt.Errorf("初始化状态失败: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("读取状态失败，未重建: %w", err)
	}
	if s.disk.Version != 1 || s.disk.Bindings == nil || len(s.disk.Bindings) > 10000 {
		return nil, errors.New("状态版本或绑定结构无效，未重建")
	}
	if err = validateConfig(s.disk.Config); err != nil {
		return nil, err
	}
	for id, b := range s.disk.Bindings {
		_, dateErr := time.Parse(time.RFC3339, b.CreatedAt)
		if id != b.ID || !validID(id) || !validRoute(b.Route) || dateErr != nil || (b.Route == api.RouteCompany && s.disk.Config.CompanyURL == "") {
			return nil, errors.New("绑定状态损坏，未重建")
		}
	}
	s.disk.Config.UpstreamsLocked = len(s.disk.Bindings) > 0
	return s, nil
}

func (s *state) config() api.Config { s.mu.Lock(); defer s.mu.Unlock(); return s.disk.Config }

func (s *state) saveConfig(c api.Config) error {
	if err := validateConfig(c); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.disk.Bindings) > 0 && (c.OfficialURL != s.disk.Config.OfficialURL || c.CompanyURL != s.disk.Config.CompanyURL) {
		return errors.New("存在绑定后上游基址已锁定，请使用独立数据目录")
	}
	c.UpstreamsLocked = len(s.disk.Bindings) > 0
	next := s.disk
	next.Config = c
	if err := s.store.Write("state.json", next); err != nil {
		return err
	}
	s.disk = next
	return nil
}

func validID(id string) bool {
	if len(id) < 1 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func (s *state) resolve(id string) (api.Route, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.disk.Bindings[id]; ok {
		return b.Route, nil
	}
	if _, ok := s.pending[id]; !ok {
		if len(s.pending) >= 256 {
			return "", errors.New("PENDING_LIMIT")
		}
		s.pending[id] = api.PendingSession{ID: id, FirstSeen: time.Now().UTC().Format(time.RFC3339), Reason: "没有可验证的新建或历史来源证据，请首次确认线路"}
	}
	return "", errors.New("SESSION_REGISTRATION_REQUIRED")
}

func (s *state) register(in api.RegisterInput) (api.Binding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validID(in.ID) || !validRoute(in.Route) {
		return api.Binding{}, errors.New("INVALID_INPUT")
	}
	if b, ok := s.disk.Bindings[in.ID]; ok {
		if b.Route != in.Route {
			return b, errors.New("SESSION_ALREADY_BOUND")
		}
		return b, nil
	}
	if _, ok := s.pending[in.ID]; !ok {
		return api.Binding{}, errors.New("SESSION_NOT_PENDING")
	}
	if in.Route == api.RouteCompany && s.disk.Config.CompanyURL == "" {
		return api.Binding{}, errors.New("UPSTREAM_NOT_CONFIGURED")
	}
	if len(s.disk.Bindings) >= 10000 {
		return api.Binding{}, errors.New("BINDING_LIMIT")
	}
	b := api.Binding{ID: in.ID, Route: in.Route, CreatedAt: time.Now().UTC().Format(time.RFC3339)}
	next := s.disk
	next.Bindings = make(map[string]api.Binding, len(s.disk.Bindings)+1)
	for k, v := range s.disk.Bindings {
		next.Bindings[k] = v
	}
	next.Bindings[in.ID] = b
	next.Config.UpstreamsLocked = true
	if err := s.store.Write("state.json", next); err != nil {
		return api.Binding{}, errors.New("STORAGE_WRITE_FAILED")
	}
	s.disk = next
	delete(s.pending, in.ID)
	return b, nil
}

func (s *state) sessions() api.Sessions {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := api.Sessions{Bindings: []api.Binding{}, Pending: []api.PendingSession{}}
	for _, b := range s.disk.Bindings {
		out.Bindings = append(out.Bindings, b)
	}
	for _, p := range s.pending {
		out.Pending = append(out.Pending, p)
	}
	sort.Slice(out.Bindings, func(i, j int) bool { return out.Bindings[i].CreatedAt > out.Bindings[j].CreatedAt })
	sort.Slice(out.Pending, func(i, j int) bool { return out.Pending[i].FirstSeen > out.Pending[j].FirstSeen })
	return out
}
