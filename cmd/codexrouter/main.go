// CodexRouter 在本机提供独立 API 与可替换静态页面。
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"codexrouter/internal/platform"
	"codexrouter/internal/router"
	"codexrouter/internal/store"
)

var version = "0.1.0-test"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version)
		return nil
	}
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		return errors.New("用法: codexrouter serve [--api-only | --ui-dir .\\ui] [--open] [--data-dir 路径] [--port 18788]")
	}
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	apiOnly := flags.Bool("api-only", false, "仅提供 API，无前端依赖")
	uiDir := flags.String("ui-dir", "", "前端静态目录")
	dataDir := flags.String("data-dir", "", "独立运行数据目录")
	port := flags.Int("port", 18788, "loopback 监听端口")
	open := flags.Bool("open", false, "启动时通过一次性片段链接打开浏览器")
	devOrigin := flags.String("dev-origin", "", "显式允许 Vite 源 http://127.0.0.1:18789")
	if err := flags.Parse(os.Args[2:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || *port < 1 || *port > 65535 {
		return errors.New("参数或端口无效")
	}
	if *apiOnly && *uiDir != "" {
		return errors.New("--api-only 与 --ui-dir 不能同时使用")
	}
	if *open && *uiDir == "" && *devOrigin == "" {
		return errors.New("打开页面需要 --ui-dir 或 --dev-origin")
	}
	if *dataDir == "" {
		d, e := platform.DefaultDataDir()
		if e != nil {
			return e
		}
		*dataDir = d
	}
	db, err := store.Open(*dataDir)
	if err != nil {
		return fmt.Errorf("状态目录不可用或已有实例持锁: %w", err)
	}
	defer db.Close()
	creds, err := platform.OpenCredentials(*dataDir)
	if err != nil {
		return err
	}
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp4", address)
	if err != nil {
		return fmt.Errorf("监听 %s 失败，未更换端口或停止其他程序: %w", address, err)
	}
	defer ln.Close()
	svc, err := router.New(router.Options{Store: db, Credentials: creds, Authority: address, DevOrigin: *devOrigin, UIDir: *uiDir})
	if err != nil {
		return err
	}
	defer svc.Close()
	host := router.HTTPServer(address, svc)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	// 前台输入仅负责本进程；不查找、重启或终止共享 Codex 进程。
	go func() {
		reader := bufio.NewScanner(os.Stdin)
		for reader.Scan() {
			switch strings.TrimSpace(reader.Text()) {
			case "open":
				base := "http://" + address
				if *devOrigin != "" {
					base = *devOrigin
				}
				if *uiDir != "" || *devOrigin != "" {
					if e := platform.OpenBrowser(base + "/#token=" + svc.Bootstrap()); e != nil {
						fmt.Fprintln(os.Stderr, "浏览器启动失败")
					}
				}
			case "quit", "exit":
				stop()
				return
			}
		}
	}()
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if host.Shutdown(deadline) != nil {
			svc.Close()
			_ = host.Close()
		}
	}()
	fmt.Printf("CodexRouter %s 正在监听 http://%s；输入 open 打开设置，quit 或 Ctrl+C 停止。\n", version, address)
	if *open {
		base := "http://" + address
		if *devOrigin != "" {
			base = *devOrigin
		}
		if err = platform.OpenBrowser(base + "/#token=" + svc.Bootstrap()); err != nil {
			return errors.New("浏览器启动失败，请重启后再试")
		}
	}
	err = host.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		<-shutdownDone
		return nil
	}
	return err
}
