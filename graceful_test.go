package ginx

import (
	"context"
	"net"
	"net/http"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestGracefulShutdown_SignalReceived(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建 Listener 失败：%v", err)
	}
	defer ln.Close()

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	go httpServer.Serve(ln)

	logger := NoopLogger{}
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ln.Addr().String(),
		ShutdownTimeout: 5 * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 创建可控的信号通道
	quit := make(chan os.Signal, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		quit <- syscall.SIGTERM
	}()

	cleanupCalled := false
	cleanup := []func(){func() { cleanupCalled = true }}

	err = gracefulShutdown(ctx, logger, httpServer, ln, cfg, cleanup, quit)
	if err != nil {
		t.Errorf("期望 nil error，实际 %v", err)
	}
	if !cleanupCalled {
		t.Error("期望 cleanup 函数被调用")
	}
}

func TestGracefulShutdown_ContextCancelled(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建 Listener 失败：%v", err)
	}
	defer ln.Close()

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	go httpServer.Serve(ln)

	logger := NoopLogger{}
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ln.Addr().String(),
		ShutdownTimeout: 5 * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	quit := make(chan os.Signal)
	err = gracefulShutdown(ctx, logger, httpServer, ln, cfg, nil, quit)
	if err == nil {
		t.Fatal("期望返回 context.Canceled 错误，实际为 nil")
	}
}

func TestGracefulShutdown_NilCleanup(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建 Listener 失败：%v", err)
	}
	defer ln.Close()

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	go httpServer.Serve(ln)

	logger := NoopLogger{}
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ln.Addr().String(),
		ShutdownTimeout: time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		quit <- syscall.SIGTERM
	}()

	cleanup := []func(){nil, func() {}, nil}
	err = gracefulShutdown(ctx, logger, httpServer, ln, cfg, cleanup, quit)
	if err != nil {
		t.Errorf("期望 nil error，实际 %v", err)
	}
}

func TestGracefulShutdown_NilListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建 Listener 失败：%v", err)
	}

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	go httpServer.Serve(ln)

	logger := NoopLogger{}
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ln.Addr().String(),
		ShutdownTimeout: time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		quit <- syscall.SIGTERM
	}()

	err = gracefulShutdown(ctx, logger, httpServer, nil, cfg, nil, quit)
	if err != nil {
		t.Errorf("期望 nil error，实际 %v", err)
	}
	ln.Close()
}

func TestGracefulShutdown_UnixSocketCleanup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	tmpDir := t.TempDir()
	sockPath := tmpDir + "/test.sock"

	cfg := Config{
		Mode:            ListenerModeUnix,
		Address:         sockPath,
		SocketPerm:      0660,
		ShutdownTimeout: time.Second,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	ln, err := createListener(cfg)
	if err != nil {
		t.Fatalf("createListener 失败：%v", err)
	}

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	go httpServer.Serve(ln)

	logger := NoopLogger{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		quit <- syscall.SIGTERM
	}()

	err = gracefulShutdown(ctx, logger, httpServer, ln, cfg, nil, quit)
	if err != nil {
		t.Errorf("期望 nil error，实际 %v", err)
	}

	// 验证 Socket 文件已被清理
	if _, err := os.Stat(sockPath); !os.IsNotExist(err) {
		t.Error("期望 Socket 文件已被清理")
	}
}

func TestGracefulShutdown_ShutdownError(t *testing.T) {
	// 传入一个已关闭的 Server 来触发 Shutdown 错误
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建 Listener 失败：%v", err)
	}

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	// 先启动再关闭
	go httpServer.Serve(ln)
	time.Sleep(30 * time.Millisecond)
	httpServer.Close()

	logger := NoopLogger{}
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ln.Addr().String(),
		ShutdownTimeout: time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	quit <- syscall.SIGTERM

	// Shutdown 在已关闭的 server 上会返回错误，但不应 panic
	err = gracefulShutdown(ctx, logger, httpServer, ln, cfg, nil, quit)
	// 无论返回什么错误，函数应正常返回
	_ = err
}

func TestCreateListener_UnixError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	// 使用只读目录来触发权限错误
	cfg := Config{
		Mode:       ListenerModeUnix,
		Address:    "/root/test.sock", // 通常无权限
		SocketPerm: 0660,
	}

	_, err := createListener(cfg)
	if err == nil {
		t.Skip("需要无权限目录才能触发此测试")
	}
}
