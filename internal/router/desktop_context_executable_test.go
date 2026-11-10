package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"codexrouter/internal/api"
	"codexrouter/internal/platform"
)

// TestDesktopPageContextExecutable 仅用独立目录、合成凭据及本地上游验收指定构建。
func TestDesktopPageContextExecutable(t *testing.T) {
	exe := os.Getenv("CODEXROUTER_CONTEXT_EXE")
	if exe == "" {
		t.Skip("设置 CODEXROUTER_CONTEXT_EXE 才执行独立EXE页面上下文验收")
	}
	exe, err := filepath.Abs(exe)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var model string
		// 只检查最小协议结构，不保存或输出请求正文。
		var envelope map[string]json.RawMessage
		body, _ := io.ReadAll(r.Body)
		if json.Unmarshal(body, &envelope) != nil {
			t.Error("实际EXE发出非JSON正文")
			w.WriteHeader(400)
			return
		}
		_ = json.Unmarshal(envelope["model"], &model)
		var items []map[string]json.RawMessage
		_ = json.Unmarshal(envelope["input"], &items)
		pageMessages := 0
		for _, item := range items {
			var kind, callID string
			_ = json.Unmarshal(item["type"], &kind)
			_ = json.Unmarshal(item["call_id"], &callID)
			if kind == "function_call_output" && callID == "" {
				t.Error("实际EXE仍发送无call_id的页面工具结果")
				w.WriteHeader(400)
				return
			}
			var content []struct{ Type, Text string }
			if json.Unmarshal(item["content"], &content) == nil && len(content) == 1 && content[0].Text == "synthetic 页面 <context>\nsecond line" {
				pageMessages++
			}
		}
		if pageMessages != 2 || model != "provider-model" || r.Header.Get("Content-Encoding") != "" || r.Header.Get("Authorization") != "Bearer synthetic-executable-company" || r.ContentLength != int64(len(body)) {
			t.Error("实际EXE页面文本、模型覆盖、身份或长度不符")
		}
		writeSyntheticCodexSSE(w, calls.Load())
	}))
	defer upstream.Close()
	dir := t.TempDir()
	creds, err := platform.OpenCredentials(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := creds.Set(BuiltinCompanyID, "synthetic-executable-company"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// 仅删除本轮独立数据目录对应的两项测试凭据。
		if err := creds.Delete(BuiltinCompanyID); err != nil {
			t.Error("清理合成公司凭据失败")
		}
		if err := creds.Delete("control"); err != nil {
			t.Error("清理独立control凭据失败")
		}
	})
	disk := diskState{Version: stateVersion, Config: DefaultConfig(), Providers: defaultProviders(time.Now().UTC().Format(time.RFC3339)), Bindings: map[string]api.Binding{}}
	disk.Config.DefaultProviderID = BuiltinCompanyID
	for i := range disk.Providers {
		disk.Providers[i].BaseURL = upstream.URL
		if disk.Providers[i].ID == BuiltinCompanyID {
			disk.Providers[i].Model = "provider-model"
		}
	}
	data, _ := json.Marshal(disk)
	if err := os.WriteFile(filepath.Join(dir, "state.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "serve", "--api-only", "--data-dir", dir, "--port", strconv.Itoa(port))
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer func() {
		_, _ = io.WriteString(stdin, "quit\n")
		select {
		case err := <-exited:
			if err != nil {
				t.Error("独立EXE异常退出")
			}
		case <-time.After(8 * time.Second):
			_ = cmd.Process.Kill()
			<-exited
			t.Error("独立EXE未正常限时退出")
		}
		stdin.Close()
	}()
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	deadline := time.Now().Add(20 * time.Second)
	for {
		resp, err := client.Get(base + "/healthz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("独立EXE健康检查超时")
		}
		time.Sleep(50 * time.Millisecond)
	}
	raw := syntheticPageRequest(syntheticPageContext("codex_apps_open_page") + "," + syntheticPageContext("codex_apps_selected_page_part_1_of_1"))
	for _, history := range []string{"new", "cold_resume"} {
		r := desktopContextRequest(t, base, "synthetic-exe-page", history, raw, true)
		resp, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !bytes.Contains(body, []byte("response.completed")) {
			t.Fatalf("实际EXE阶段%s状态=%d", history, resp.StatusCode)
		}
	}
	persisted, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil || json.Unmarshal(persisted, &disk) != nil || disk.Bindings["synthetic-exe-page"].ProviderID != BuiltinCompanyID || calls.Load() != 2 {
		t.Fatal("实际EXE未固定公司绑定，或发生额外上游请求")
	}
	t.Log("实际EXE：zstd新会话自动绑定company、模型覆盖、页面文本保留及cold_resume两轮完成；上游请求恰好2次")
}
