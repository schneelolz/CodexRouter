package router

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 此 fixture 只编入测试二进制，以合成状态提供真实 API/静态托管联调。
func TestBrowserFixtureServer(t *testing.T) {
	token := os.Getenv("CODEXROUTER_E2E_TOKEN")
	if token == "" {
		t.Skip("仅供隔离浏览器集成测试")
	}
	ui, err := filepath.Abs("../../frontend/dist")
	if err != nil {
		t.Fatal(err)
	}
	s, _, _ := newSecurityServer(t, func(o *Options) { o.UIDir = ui })
	s.bootstrap = digest(token)
	s.bootstrapExpiry = time.Now().Add(2 * time.Minute)
	host := HTTPServer("127.0.0.1:18788", s)
	timer := time.AfterFunc(115*time.Second, func() { _ = host.Close() })
	defer timer.Stop()
	if err = host.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		t.Fatal(err)
	}
}
