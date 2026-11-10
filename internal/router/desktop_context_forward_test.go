package router

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"codexrouter/internal/api"
)

type desktopForwardCapture struct {
	body          []byte
	encoding      string
	length        int64
	authorization string
	identityLeak  bool
}

func desktopContextRequest(t *testing.T, base, id, history string, raw []byte, compressed bool) *http.Request {
	t.Helper()
	r := inferenceRequest(t, base, id, history)
	if compressed {
		raw = compressedFixture(t, raw)
		r.Header.Set("Content-Encoding", "zstd")
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	r.ContentLength = int64(len(raw))
	r.Header.Set("Authorization", "Bearer synthetic-official")
	r.Header.Set("Chatgpt-Account-Id", "synthetic-account")
	r.Header.Set("X-Openai-Internal-Codex-Responses-Lite", "true")
	return r
}

func TestDesktopPageContextForwarding(t *testing.T) {
	for _, provider := range []string{BuiltinCompanyID, BuiltinOfficialID} {
		for _, model := range []string{"", "provider-model"} {
			for _, compressed := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/model=%t/zstd=%t", provider, model != "", compressed), func(t *testing.T) {
					captures := make(chan desktopForwardCapture, 1)
					upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						raw, _ := io.ReadAll(r.Body)
						leaked := r.Header.Get("Chatgpt-Account-Id") != "" || r.Header.Get("Thread-Id") != "" || r.Header.Get("X-Openai-Internal-Codex-Responses-Lite") != ""
						captures <- desktopForwardCapture{raw, r.Header.Get("Content-Encoding"), r.ContentLength, r.Header.Get("Authorization"), leaked}
						writeSyntheticCodexSSE(w, 1)
					}))
					defer upstream.Close()
					s, host := liveRouter(t, upstream.URL)
					cfg := s.state.config()
					cfg.DefaultProviderID = provider
					cfg.ConnectTimeoutMS, cfg.HeaderTimeoutMS, cfg.IdleTimeoutMS, cfg.WriteTimeoutMS = 3000, 3000, 3000, 3000
					if err := s.state.saveConfig(cfg); err != nil {
						t.Fatal(err)
					}
					if _, err := s.state.updateProvider(provider, api.ProviderUpdateInput{Name: "synthetic", BaseURL: upstream.URL, Model: model}); err != nil {
						t.Fatal(err)
					}
					if err := s.creds.Set(BuiltinCompanyID, "synthetic-company"); err != nil {
						t.Fatal(err)
					}
					raw := syntheticPageRequest(syntheticPageContext("codex_apps_open_page") + "," + syntheticPageContext("codex_apps_selected_page_part_1_of_1"))
					r := desktopContextRequest(t, host.URL, "synthetic-page-new", "new", raw, compressed)
					wire, _ := io.ReadAll(r.Body)
					r.Body = io.NopCloser(bytes.NewReader(wire))
					resp, err := host.Client().Do(r)
					if err != nil {
						t.Fatal(err)
					}
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if resp.StatusCode != 200 {
						t.Fatalf("新会话未直接转发: %d", resp.StatusCode)
					}
					capture := <-captures
					if capture.length != int64(len(capture.body)) {
						t.Fatal("转发长度与正文不一致")
					}
					if provider == BuiltinOfficialID && model == "" {
						if !bytes.Equal(capture.body, wire) || capture.encoding != r.Header.Get("Content-Encoding") {
							t.Fatal("官方原始字节或编码改变")
						}
					}
					decoded, ok := decodeRequestEvidence(capture.body, []string{capture.encoding})
					if !ok {
						t.Fatal("转发后的正文编码不一致")
					}
					var result struct {
						Model   string          `json:"model"`
						Unknown json.RawMessage `json:"unknown"`
						Input   []struct {
							Type, Role, Name, ID, Output string
							Content                      []struct{ Type, Text string }
						} `json:"input"`
					}
					// 原用户content是字符串，只解码要检查的两个页面项。
					var envelope map[string]json.RawMessage
					_ = json.Unmarshal(decoded, &envelope)
					_ = json.Unmarshal(envelope["model"], &result.Model)
					result.Unknown = envelope["unknown"]
					var input []json.RawMessage
					_ = json.Unmarshal(envelope["input"], &input)
					_ = json.Unmarshal([]byte("["+string(input[1])+","+string(input[2])+"]"), &result.Input)
					wantModel := "client-model"
					if model != "" {
						wantModel = model
					}
					if result.Model != wantModel || !bytes.Equal(result.Unknown, []byte(`{"keep":[1,true,"value"]}`)) {
						t.Fatal("模型覆盖或顶层扩展字段丢失")
					}
					for _, item := range result.Input {
						if provider == BuiltinCompanyID {
							if item.Type != "message" || item.Role != "user" || item.ID != "" || item.Name != "" || item.Output != "" || len(item.Content) != 1 || item.Content[0].Text != "synthetic 页面 <context>\nsecond line" {
								t.Fatal("公司页面附件转换不正确或文本丢失")
							}
						} else if item.Type != "function_call_output" || item.Name == "" {
							t.Fatal("官方页面格式被转换")
						}
					}
					if provider == BuiltinCompanyID && (capture.encoding != "" || capture.identityLeak || capture.authorization != "Bearer synthetic-company") {
						t.Fatal("公司请求编码或身份隔离错误")
					}
					s.state.mu.Lock()
					binding := s.state.disk.Bindings["synthetic-page-new"]
					s.state.mu.Unlock()
					if binding.ProviderID != provider {
						t.Fatal("新会话未使用默认供应商固定绑定")
					}
				})
			}
		}
	}
}

func TestDesktopPageContextRegistrationAndContinuation(t *testing.T) {
	var calls atomic.Int64
	captures := make(chan []byte, 4)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		raw, _ := io.ReadAll(r.Body)
		captures <- raw
		if r.Header.Get("Authorization") != "Bearer synthetic-company" {
			t.Error("已绑定会话随默认值切到了官方")
		}
		writeSyntheticCodexSSE(w, calls.Load())
	}))
	defer upstream.Close()
	s, host := liveRouter(t, upstream.URL)
	cfg := s.state.config()
	cfg.DefaultProviderID = BuiltinCompanyID
	cfg.ConnectTimeoutMS, cfg.HeaderTimeoutMS, cfg.IdleTimeoutMS, cfg.WriteTimeoutMS = 3000, 3000, 3000, 3000
	_ = s.state.saveConfig(cfg)
	_ = s.creds.Set(BuiltinCompanyID, "synthetic-company")
	request := func(id, history string, raw []byte, compressed bool, path string) int {
		r := desktopContextRequest(t, host.URL, id, history, raw, compressed)
		r.URL.Path = path
		resp, err := host.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp.StatusCode
	}
	page := syntheticPageContext("codex_apps_open_page")
	raw := syntheticPageRequest(page)
	if got := request("unknown-cold", "cold_resume", raw, true, "/responses"); got != 409 || calls.Load() != 0 {
		t.Fatal("未知恢复会话绕过登记")
	}
	if _, err := s.state.register(api.RegisterInput{ID: "unknown-cold", ProviderID: BuiltinCompanyID}); err != nil {
		t.Fatal(err)
	}
	cfg.DefaultProviderID = BuiltinOfficialID
	_ = s.state.saveConfig(cfg)
	if got := request("unknown-cold", "cold_resume", raw, true, "/responses"); got != 200 {
		t.Fatalf("登记后重试失败: %d", got)
	}
	if bytes.Contains(<-captures, []byte(`"function_call_output"`)) {
		t.Fatal("登记后的页面上下文仍以工具结果发送")
	}
	toolHistory := []byte(`{"input":[` + page + `,{"type":"function_call","call_id":"synthetic-call","name":"synthetic-tool","arguments":"{}"},{"type":"function_call_output","call_id":"synthetic-call","output":"synthetic actual tool output"}]}`)
	if got := request("unknown-cold", "new", toolHistory, false, "/responses"); got != 200 {
		t.Fatal("已绑定会话工具续接失败")
	}
	forwarded := <-captures
	if !bytes.Contains(forwarded, []byte(`"call_id":"synthetic-call"`)) || !bytes.Contains(forwarded, []byte("synthetic actual tool output")) || bytes.Contains(forwarded, []byte("codex_apps_open_page")) {
		t.Fatal("真实工具关联丢失或页面上下文没有转换")
	}
	if got := request("unknown-tool", "new", toolHistory, false, "/responses"); got != 409 || calls.Load() != 2 {
		t.Fatal("真实未知工具历史被自动转发")
	}
	if got := request("unknown-cold", "cold_resume", raw, false, "/responses/compact"); got != 200 {
		t.Fatal("压缩端点请求失败")
	}
	if !bytes.Equal(<-captures, raw) {
		t.Fatal("页面转换不应作用于compact")
	}
}

func TestDesktopPageContextUnchangedWireFallback(t *testing.T) {
	for _, tc := range []struct{ name, body, encoding string }{
		{"普通正文", ` { "input": [{"role":"user","content":"synthetic"}], "unknown": true } `, ""},
		{"未知编码", "synthetic opaque body", "br"},
		{"损坏zstd", "synthetic not zstd", "zstd"},
		{"畸形JSON", `{"input":`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				if string(raw) != tc.body || r.Header.Get("Content-Encoding") != tc.encoding || r.ContentLength != int64(len(raw)) {
					t.Error("无法转换或不需转换的正文没有原样转发")
				}
				w.WriteHeader(204)
			}))
			defer upstream.Close()
			s, host := liveRouter(t, upstream.URL)
			cfg := s.state.config()
			cfg.ConnectTimeoutMS, cfg.HeaderTimeoutMS, cfg.IdleTimeoutMS, cfg.WriteTimeoutMS = 3000, 3000, 3000, 3000
			_ = s.state.saveConfig(cfg)
			_ = s.creds.Set(BuiltinCompanyID, "synthetic-company")
			_, _ = s.state.resolve("already-bound")
			if _, err := s.state.register(api.RegisterInput{ID: "already-bound", ProviderID: BuiltinCompanyID}); err != nil {
				t.Fatal(err)
			}
			r := desktopContextRequest(t, host.URL, "already-bound", "cold_resume", []byte(tc.body), false)
			if tc.encoding != "" {
				r.Header.Set("Content-Encoding", tc.encoding)
			}
			resp, err := host.Client().Do(r)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != 204 {
				t.Fatalf("透传状态=%d", resp.StatusCode)
			}
		})
	}
}

func TestDesktopPageContextBodyLimitNeverReachesUpstream(t *testing.T) {
	var calls atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer upstream.Close()
	s, host := liveRouter(t, upstream.URL)
	_ = s.creds.Set(BuiltinCompanyID, "synthetic-company")
	_, _ = s.state.resolve("already-bound")
	_, _ = s.state.register(api.RegisterInput{ID: "already-bound", ProviderID: BuiltinCompanyID})
	r := desktopContextRequest(t, host.URL, "already-bound", "cold_resume", []byte(strings.Repeat("x", maxEvidenceBody+1)), false)
	resp, err := host.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 413 || calls.Load() != 0 {
		t.Fatal("超限API Key正文被转发")
	}
}
