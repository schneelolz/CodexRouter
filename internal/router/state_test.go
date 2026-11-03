package router

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"codexrouter/internal/api"
)

func testState(t *testing.T) (*state, *testPersistence) {
	t.Helper()
	p := &testPersistence{}
	s, err := loadState(p)
	if err != nil {
		t.Fatal(err)
	}
	return s, p
}

func TestStateInitialAndCorruptStorageNeverSilentlyRebuilt(t *testing.T) {
	for _, test := range []struct {
		name string
		p    *testPersistence
	}{
		{"读取失败", &testPersistence{readErr: errors.New("synthetic read failure")}},
		{"JSON 损坏", &testPersistence{data: []byte(`{"version":`)}},
		{"版本不兼容", &testPersistence{data: []byte(`{"version":2,"config":{},"bindings":{}}`)}},
		{"绑定结构缺失", &testPersistence{data: []byte(`{"version":1,"config":{},"bindings":null}`)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			before, _ := test.p.snapshot()
			if _, err := loadState(test.p); err == nil {
				t.Fatal("损坏或不可读状态未阻止启动")
			}
			after, writes := test.p.snapshot()
			if !bytes.Equal(before, after) || writes != 0 {
				t.Fatal("失败启动重建或修改了原状态")
			}
		})
	}
	p := &testPersistence{writeErr: errors.New("synthetic init write failure")}
	if _, err := loadState(p); err == nil {
		t.Fatal("首次状态不能持久化时仍启动")
	}
	s, clean := testState(t)
	if c := s.config(); c.DefaultRoute != api.RouteOfficial || c.CompanyURL != "" || c.UpstreamsLocked {
		t.Fatal("初始配置没有保持保守默认")
	}
	data, writes := clean.snapshot()
	if len(data) == 0 || writes != 1 {
		t.Fatal("首次配置未成功持久化")
	}
}

func TestInvalidPersistedBindingPreventsStartup(t *testing.T) {
	for _, binding := range []api.Binding{
		{ID: "different", Route: api.RouteOfficial, CreatedAt: "2026-11-03T00:00:00Z"},
		{ID: "session", Route: "invalid", CreatedAt: "2026-11-03T00:00:00Z"},
		{ID: "session", Route: api.RouteOfficial, CreatedAt: "not-a-time"},
		{ID: "session", Route: api.RouteCompany, CreatedAt: "2026-11-03T00:00:00Z"},
	} {
		disk := diskState{Version: 1, Config: DefaultConfig(), Bindings: map[string]api.Binding{"session": binding}}
		data, err := json.Marshal(disk)
		if err != nil {
			t.Fatal(err)
		}
		p := &testPersistence{data: data}
		if _, err := loadState(p); err == nil {
			t.Fatal("损坏绑定未阻止启动")
		}
		_, writes := p.snapshot()
		if writes != 0 {
			t.Fatal("损坏绑定被静默重写")
		}
	}
	disk := diskState{Version: 1, Config: DefaultConfig(), Bindings: make(map[string]api.Binding, 10001)}
	for i := range 10001 {
		id := fmt.Sprintf("thread-%d", i)
		disk.Bindings[id] = api.Binding{ID: id, Route: api.RouteOfficial, CreatedAt: time.Now().UTC().Format(time.RFC3339)}
	}
	data, err := json.Marshal(disk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loadState(&testPersistence{data: data}); err == nil {
		t.Fatal("超限持久化绑定未阻止启动")
	}
}

func TestConfigWriteFailurePreservesPublishedAndStoredConfig(t *testing.T) {
	s, p := testState(t)
	before := s.config()
	storedBefore, _ := p.snapshot()
	next := before
	next.HeaderTimeoutMS += 1000
	p.setWriteError(errors.New("synthetic write failure"))
	if err := s.saveConfig(next); err == nil {
		t.Fatal("持久化失败未返回错误")
	}
	storedAfter, _ := p.snapshot()
	if got := s.config(); got != before || !bytes.Equal(storedBefore, storedAfter) {
		t.Fatal("配置写入失败后发布了未持久化配置")
	}
	p.setWriteError(nil)
	if err := s.saveConfig(next); err != nil {
		t.Fatal(err)
	}
	restarted, err := loadState(p)
	if err != nil || restarted.config().HeaderTimeoutMS != next.HeaderTimeoutMS {
		t.Fatal("恢复后的配置写入或重启读取失败")
	}
}

func TestConfigAPIFailureKeepsLastConfigAndRedactsBackendError(t *testing.T) {
	s, p, _ := newSecurityServer(t, nil)
	cookie, csrf := securityLogin(t, s)
	before := s.state.config()
	next := before
	next.IdleTimeoutMS += 1000
	data, _ := json.Marshal(next)
	p.setWriteError(errors.New("synthetic-private-filesystem-path"))
	w := securityRequest(s, securityRequestOptions{method: http.MethodPut, path: "/api/v1/config", body: string(data), origin: "http://" + s.authority, cookie: cookie, csrf: csrf})
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "CONFIG_SAVE_FAILED") || strings.Contains(w.Body.String(), "synthetic-private-filesystem-path") {
		t.Fatal("配置写失败未安全报告")
	}
	if s.state.config() != before {
		t.Fatal("API 保存失败改变了当前配置")
	}
}

func TestUnknownSessionsRequireRegistrationBeforeBinding(t *testing.T) {
	s, p := testState(t)
	if _, err := s.resolve("session-new"); err == nil || err.Error() != "SESSION_REGISTRATION_REQUIRED" {
		t.Fatal("来源不明会话未要求首次登记")
	}
	if _, err := s.resolve("session-new"); err == nil {
		t.Fatal("重复未知请求被自动绑定")
	}
	if got := s.sessions(); len(got.Pending) != 1 || len(got.Bindings) != 0 {
		t.Fatal("待登记去重或未绑定规则错误")
	}
	_, writes := p.snapshot()
	if writes != 1 {
		t.Fatal("来源不明请求产生了持久绑定")
	}
	if _, err := s.register(api.RegisterInput{ID: "not-pending", Route: api.RouteOfficial}); err == nil || err.Error() != "SESSION_NOT_PENDING" {
		t.Fatal("不在待登记列表的会话可直接登记")
	}
	if _, err := s.register(api.RegisterInput{ID: "session-new", Route: api.RouteCompany}); err == nil || err.Error() != "UPSTREAM_NOT_CONFIGURED" {
		t.Fatal("未配置公司地址时可绑定公司线路")
	}
}

func TestBindingWriteMustSucceedBeforeRouteBecomesAvailable(t *testing.T) {
	s, p := testState(t)
	_, _ = s.resolve("session-one")
	before, _ := p.snapshot()
	p.setWriteError(errors.New("synthetic disk failure"))
	if _, err := s.register(api.RegisterInput{ID: "session-one", Route: api.RouteOfficial}); err == nil || err.Error() != "STORAGE_WRITE_FAILED" {
		t.Fatal("绑定写失败未返回稳定错误码")
	}
	after, _ := p.snapshot()
	if got := s.sessions(); len(got.Bindings) != 0 || len(got.Pending) != 1 || s.config().UpstreamsLocked || !bytes.Equal(before, after) {
		t.Fatal("绑定写失败仍发布了绑定或丢失了待登记项")
	}
	if _, err := s.resolve("session-one"); err == nil {
		t.Fatal("未持久化的会话可以转发")
	}
	p.setWriteError(nil)
	binding, err := s.register(api.RegisterInput{ID: "session-one", Route: api.RouteOfficial})
	if err != nil || binding.Route != api.RouteOfficial {
		t.Fatal("存储恢复后无法登记")
	}
	if route, err := s.resolve("session-one"); err != nil || route != api.RouteOfficial {
		t.Fatal("持久化成功后无法解析绑定")
	}
}

func TestConcurrentFirstRequestsAndRegistrationHaveOneBinding(t *testing.T) {
	s, p := testState(t)
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.resolve("session-concurrent"); err == nil || err.Error() != "SESSION_REGISTRATION_REQUIRED" {
				t.Error("并发未知会话未保持待登记")
			}
		}()
	}
	wg.Wait()
	if len(s.sessions().Pending) != 1 {
		t.Fatal("并发首次请求产生了重复待登记项")
	}
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.register(api.RegisterInput{ID: "session-concurrent", Route: api.RouteOfficial}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := s.sessions(); len(got.Bindings) != 1 || len(got.Pending) != 0 {
		t.Fatal("并发登记未形成唯一绑定")
	}
	_, writes := p.snapshot()
	if writes != 2 {
		t.Fatalf("同一会话应只写入一次绑定，含初始化实际写入次数 %d", writes)
	}
}

func TestDefaultSwitchRestartAndUpstreamLockPreserveBindings(t *testing.T) {
	s, p := testState(t)
	config := s.config()
	config.CompanyURL = "http://127.0.0.1:19999/v1"
	if err := s.saveConfig(config); err != nil {
		t.Fatal(err)
	}
	_, _ = s.resolve("official-thread")
	if _, err := s.register(api.RegisterInput{ID: "official-thread", Route: api.RouteOfficial}); err != nil {
		t.Fatal(err)
	}
	config = s.config()
	config.DefaultRoute = api.RouteCompany
	config.HeaderTimeoutMS += 1000
	if err := s.saveConfig(config); err != nil {
		t.Fatal("产生绑定后应仍允许切换新会话默认值和超时")
	}
	_, _ = s.resolve("company-thread")
	if _, err := s.register(api.RegisterInput{ID: "company-thread", Route: api.RouteCompany}); err != nil {
		t.Fatal(err)
	}
	_, _ = s.resolve("unknown-history-thread")
	for _, field := range []string{"official", "company"} {
		changed := s.config()
		if field == "official" {
			changed.OfficialURL = "https://example.test/different"
		} else {
			changed.CompanyURL = "http://127.0.0.1:20000/v1"
		}
		if err := s.saveConfig(changed); err == nil {
			t.Fatalf("已有绑定后仍能修改 %s 上游基址", field)
		}
	}
	if _, err := s.register(api.RegisterInput{ID: "official-thread", Route: api.RouteCompany}); err == nil || err.Error() != "SESSION_ALREADY_BOUND" {
		t.Fatal("允许已有会话跨线路迁移")
	}
	restarted, err := loadState(p)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]api.Route{"official-thread": api.RouteOfficial, "company-thread": api.RouteCompany} {
		if got, err := restarted.resolve(id); err != nil || got != want {
			t.Fatalf("默认切换/重启改变了原绑定 %s", id)
		}
	}
	if !restarted.config().UpstreamsLocked || restarted.config().DefaultRoute != api.RouteCompany {
		t.Fatal("重启未恢复锁定状态和默认配置")
	}
	if route, err := restarted.resolve("unknown-history-thread"); err == nil || route != "" {
		t.Fatal("公司默认下来源不明历史会话被自动发送")
	}
}

func TestConcurrentConflictingRegistrationCannotMigrate(t *testing.T) {
	s, _ := testState(t)
	config := s.config()
	config.CompanyURL = "http://127.0.0.1:19999/v1"
	if err := s.saveConfig(config); err != nil {
		t.Fatal(err)
	}
	_, _ = s.resolve("competing-thread")
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			route := api.RouteOfficial
			if i%2 == 1 {
				route = api.RouteCompany
			}
			_, err := s.register(api.RegisterInput{ID: "competing-thread", Route: route})
			if err != nil && err.Error() != "SESSION_ALREADY_BOUND" {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got := s.sessions()
	if len(got.Bindings) != 1 || !validRoute(got.Bindings[0].Route) {
		t.Fatal("冲突并发登记没有形成唯一合法绑定")
	}
	want := got.Bindings[0].Route
	for range 20 {
		if route, err := s.resolve("competing-thread"); err != nil || route != want {
			t.Fatal("已确定的并发绑定不稳定")
		}
	}
}

func TestPendingAndBindingCountsAreBounded(t *testing.T) {
	s, _ := testState(t)
	for i := range 256 {
		_, _ = s.resolve(fmt.Sprintf("pending-%d", i))
	}
	if _, err := s.resolve("overflow-pending"); err == nil || err.Error() != "PENDING_LIMIT" {
		t.Fatal("待登记数量未遵守 256 条边界")
	}
	s.mu.Lock()
	for i := range 10000 {
		id := fmt.Sprintf("binding-%d", i)
		s.disk.Bindings[id] = api.Binding{ID: id, Route: api.RouteOfficial}
	}
	s.mu.Unlock()
	if _, err := s.register(api.RegisterInput{ID: "pending-0", Route: api.RouteOfficial}); err == nil || err.Error() != "BINDING_LIMIT" {
		t.Fatal("绑定数量未遵守 10000 条边界")
	}
}

func TestConfigAndSessionInputValidation(t *testing.T) {
	for _, edit := range []func(*api.Config){
		func(c *api.Config) { c.Version = 2 },
		func(c *api.Config) { c.DefaultRoute = "unknown" },
		func(c *api.Config) { c.DefaultRoute = api.RouteCompany },
		func(c *api.Config) { c.OfficialURL = "" },
		func(c *api.Config) { c.OfficialURL = "https://user:password@example.test/v1" },
		func(c *api.Config) { c.OfficialURL = "https://example.test/v1?secret=value" },
		func(c *api.Config) { c.OfficialURL = "https://example.test/v1#fragment" },
		func(c *api.Config) { c.OfficialURL = "file:///tmp/state" },
		func(c *api.Config) { c.OfficialURL = "http://8.8.8.8/v1" },
		func(c *api.Config) { c.OfficialURL = "http://example.test/v1" },
		func(c *api.Config) { c.OfficialURL = "https://example.test/%2e%2e/private" },
		func(c *api.Config) { c.ConnectTimeoutMS = 99 },
		func(c *api.Config) { c.HeaderTimeoutMS = 3600001 },
		func(c *api.Config) { c.MaxConcurrent = 0 },
		func(c *api.Config) { c.MaxConcurrent = 129 },
	} {
		config := DefaultConfig()
		edit(&config)
		if err := validateConfig(config); err == nil {
			t.Fatal("不合法配置通过校验")
		}
	}
	for _, id := range []string{"", "contains space", "../path", strings.Repeat("x", 129), "中文", "with\nline"} {
		if validID(id) {
			t.Fatalf("不安全会话标识通过校验: %q", id)
		}
	}
	for _, id := range []string{"thread-123", "thread_123", "123ABC", strings.Repeat("x", 128)} {
		if !validID(id) {
			t.Fatal("合法会话标识未通过校验")
		}
	}
}

func TestThreadIdentityRequiresConsistentEvidence(t *testing.T) {
	for _, test := range []struct {
		name     string
		thread   string
		session  string
		metadata string
		code     string
	}{
		{name: "没有会话标识", code: "SESSION_ID_REQUIRED"},
		{name: "非法标识", thread: "thread,other", code: "SESSION_ID_REQUIRED"},
		{name: "握手标识冲突", thread: "thread-one", session: "thread-two", code: "SESSION_ID_CONFLICT"},
		{name: "元数据线程冲突", thread: "thread-one", metadata: `{"thread_id":"thread-two","history_initialization":"new"}`, code: "SESSION_ID_CONFLICT"},
		{name: "元数据会话冲突", thread: "thread-one", metadata: `{"thread_id":"thread-one","session_id":"thread-two"}`, code: "SESSION_ID_CONFLICT"},
		{name: "父标识无效", thread: "thread-one", metadata: `{"thread_id":"thread-one","forked_from_thread_id":"../parent"}`, code: "SESSION_ID_CONFLICT"},
		{name: "格式错误", thread: "thread-one", metadata: `{`, code: "SESSION_METADATA_INVALID"},
		{name: "元数据超限", thread: "thread-one", metadata: strings.Repeat("x", 8193), code: "SESSION_METADATA_INVALID"},
		{name: "无来源证据仍可识别", thread: "thread-one"},
		{name: "新线程元数据", thread: "thread-one", session: "thread-one", metadata: `{"thread_id":"thread-one","session_id":"thread-one","history_initialization":"new","future_field":{"retained_by_forward":true}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18788/responses", nil)
			if test.thread != "" {
				r.Header.Set("Thread-Id", test.thread)
			}
			if test.session != "" {
				r.Header.Set("Session-Id", test.session)
			}
			if test.metadata != "" {
				r.Header.Set("X-Codex-Turn-Metadata", test.metadata)
			}
			evidence, err := identity(r)
			if test.code != "" {
				if err == nil || err.Error() != test.code {
					t.Fatalf("不一致身份错误=%v，期望 %s", err, test.code)
				}
			} else if err != nil || evidence.ThreadID != test.thread {
				t.Fatalf("一致身份解析失败: %+v %v", evidence, err)
			}
		})
	}
	for _, header := range []string{"Thread-Id", "Session-Id", "X-Codex-Turn-Metadata"} {
		t.Run("重复头部"+header, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18788/responses", nil)
			r.Header.Set("Thread-Id", "thread-one")
			r.Header.Set("Session-Id", "thread-one")
			r.Header.Set("X-Codex-Turn-Metadata", `{"thread_id":"thread-one","history_initialization":"new"}`)
			r.Header.Add(header, "conflicting-extra-value")
			if _, err := identity(r); err == nil {
				t.Fatalf("忽略了重复 %s 中的冲突身份", header)
			}
		})
	}
}

func TestNewEvidenceUsesCurrentDefaultAndKnownForkInheritsParent(t *testing.T) {
	s, p := testState(t)
	config := s.config()
	config.CompanyURL = "http://127.0.0.1:19999/v1"
	if err := s.saveConfig(config); err != nil {
		t.Fatal(err)
	}
	if route, err := s.resolveEvidence(threadEvidence{ThreadID: "official-parent", History: "new"}); err != nil || route != api.RouteOfficial {
		t.Fatal("可靠新建证据没有使用当时的官方默认线路")
	}
	config = s.config()
	config.DefaultRoute = api.RouteCompany
	if err := s.saveConfig(config); err != nil {
		t.Fatal(err)
	}
	if route, err := s.resolveEvidence(threadEvidence{ThreadID: "company-parent", History: "new"}); err != nil || route != api.RouteCompany {
		t.Fatal("默认切换后的可靠新会话没有绑定公司线路")
	}
	if route, err := s.resolveEvidence(threadEvidence{ThreadID: "official-child", History: "cold_fork", Parent: "official-parent"}); err != nil || route != api.RouteOfficial {
		t.Fatal("已知来源 fork 未继承父线程，或误用公司默认")
	}
	if route, err := s.resolveEvidence(threadEvidence{ThreadID: "company-child", History: "cold_fork", Parent: "company-parent"}); err != nil || route != api.RouteCompany {
		t.Fatal("公司父线程 fork 未继承线路")
	}
	if route, err := s.resolveEvidence(threadEvidence{ThreadID: "official-parent", History: "new"}); err != nil || route != api.RouteOfficial {
		t.Fatal("已有绑定被重复的新建元数据改线")
	}
	restarted, err := loadState(p)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]api.Route{"official-parent": api.RouteOfficial, "official-child": api.RouteOfficial, "company-parent": api.RouteCompany, "company-child": api.RouteCompany} {
		if route, err := restarted.resolveEvidence(threadEvidence{ThreadID: id, History: "cold_resume"}); err != nil || route != want {
			t.Fatalf("重启恢复改变已有绑定 %s", id)
		}
	}
}

func TestUnprovenHistoryEvidenceStaysPendingUnderCompanyDefault(t *testing.T) {
	s, _ := testState(t)
	config := s.config()
	config.CompanyURL = "http://127.0.0.1:19999/v1"
	config.DefaultRoute = api.RouteCompany
	if err := s.saveConfig(config); err != nil {
		t.Fatal(err)
	}
	for _, evidence := range []threadEvidence{
		{ThreadID: "no-metadata"},
		{ThreadID: "cold-resume", History: "cold_resume"},
		{ThreadID: "unknown-fork", History: "cold_fork", Parent: "missing-parent"},
		{ThreadID: "missing-fork-parent", History: "cold_fork"},
		{ThreadID: "future-history", History: "future-kind"},
		{ThreadID: "conflicting-new-parent", History: "new", Parent: "missing-parent"},
	} {
		if route, err := s.resolveEvidence(evidence); err == nil || err.Error() != "SESSION_REGISTRATION_REQUIRED" || route != "" {
			t.Fatalf("来源不明历史被自动分配: %+v %s %v", evidence, route, err)
		}
	}
	if got := s.sessions(); len(got.Bindings) != 0 || len(got.Pending) != 6 {
		t.Fatal("不可靠来源证据产生持久绑定或丢失待登记项")
	}
}

func TestEvidenceBindingWriteFailureAndConcurrentFirstRequest(t *testing.T) {
	s, p := testState(t)
	p.setWriteError(errors.New("synthetic evidence write failure"))
	if route, err := s.resolveEvidence(threadEvidence{ThreadID: "new-thread", History: "new"}); err == nil || err.Error() != "STORAGE_WRITE_FAILED" || route != "" {
		t.Fatal("可靠新建证据在落盘失败时仍获准转发")
	}
	if len(s.sessions().Bindings) != 0 || s.config().UpstreamsLocked {
		t.Fatal("证据绑定写入失败改变了内存状态")
	}
	p.setWriteError(nil)
	_, writesBefore := p.snapshot()
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if route, err := s.resolveEvidence(threadEvidence{ThreadID: "new-thread", History: "new"}); err != nil || route != api.RouteOfficial {
				t.Error("并发新建证据没有形成唯一稳定线路")
			}
		}()
	}
	wg.Wait()
	_, writesAfter := p.snapshot()
	if len(s.sessions().Bindings) != 1 || writesAfter-writesBefore != 1 {
		t.Fatal("并发可靠新建证据重复持久化了绑定")
	}
}
