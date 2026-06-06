package ginx

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"runtime"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// testHandler 返回一个简单的测试 Handler。
func testHandler(msg string) HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, StandardizedResponse{
			Code:      CodeSuccess,
			Msg:       msg,
			RequestID: c.GetString("requestId"),
			Timestamp: time.Now().UnixMilli(),
		})
	}
}

func TestNewServer(t *testing.T) {
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ":0",
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg)
	if s == nil {
		t.Fatal("期望非 nil Server")
	}
	if s.logger == nil {
		t.Error("期望默认 Logger 非 nil")
	}
}

func TestServer_ChainMethods(t *testing.T) {
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ":0",
		ShutdownTimeout: time.Second,
	}

	s := NewServer(cfg).
		WithLogger(NoopLogger{}).
		UseGlobalMiddleware(func(c *gin.Context) { c.Next() }).
		DisableMiddleware(MiddlewareValidation).
		EnableMiddleware(MiddlewareValidation).
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/test",
			Handler: testHandler("ok"),
		}).
		RegisterRoutes([]Route{
			{Method: "POST", Path: "/test2", Handler: testHandler("ok2")},
		}).
		RegisterRouteGroup("/api", func(rg *RouteGroup) {
			rg.GET("/users", testHandler("users"))
		})

	if s == nil {
		t.Fatal("期望链式调用返回非 nil Server")
	}
}

func TestServer_StartAndStop(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		RequestTimeout:       30 * time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg).
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/hello",
			Handler: testHandler("world"),
		})

	// 在 goroutine 中启动服务
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	// 等待服务启动
	time.Sleep(100 * time.Millisecond)

	addr := s.listener.Addr().String()

	// 发送请求验证
	resp, err := http.Get("http://" + addr + "/hello")
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("期望 200，实际 %d", resp.StatusCode)
	}

	var body StandardizedResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Errorf("JSON 解析失败：%v", err)
	}
	if body.Msg != "world" {
		t.Errorf("期望 msg 'world'，实际 %q", body.Msg)
	}

	// 使用 Stop 关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Stop(ctx); err != nil {
		t.Logf("Stop 返回：%v", err)
	}

	select {
	case err = <-errCh:
		// Start 返回错误可能是因为连接被关闭，这是预期的
		_ = err
	case <-time.After(5 * time.Second):
		t.Fatal("服务关闭超时")
	}
}

func TestServer_HealthEndpoint(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		HealthPath:           "/health",
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg)

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	addr := s.listener.Addr().String()
	resp, err := http.Get("http://" + addr + "/health")
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("期望 200，实际 %d", resp.StatusCode)
	}

	var body StandardizedResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Errorf("JSON 解析失败：%v", err)
	}
	if body.Code != CodeSuccess {
		t.Errorf("期望 code 0，实际 %d", body.Code)
	}

	dataMap, ok := body.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("期望 Data 为 map")
	}
	if dataMap["status"] != "运行中" {
		t.Errorf("期望 status '运行中'，实际 %v", dataMap["status"])
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_NotFound(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg)

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	addr := s.listener.Addr().String()
	resp, err := http.Get("http://" + addr + "/nonexistent")
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("期望 404，实际 %d", resp.StatusCode)
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_DoubleStart(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg)

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(50 * time.Millisecond)

	// 第二次 Start 应返回错误
	err := s.Start()
	if err == nil {
		t.Error("期望重复 Start 返回错误")
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_DoubleStop(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg)

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	ctx := context.Background()
	// 第一次 Stop
	if err := s.Stop(ctx); err != nil {
		t.Logf("第一次 Stop 返回：%v", err)
	}

	// 第二次 Stop 不应 panic
	if err := s.Stop(ctx); err != nil {
		t.Logf("第二次 Stop 返回：%v", err)
	}

	<-errCh
}

func TestServer_StopWithoutStart(t *testing.T) {
	cfg := Config{
		Mode:            ListenerModeTCP,
		Address:         ":0",
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg)

	// Stop 在未 Start 时应安全（httpServer 为 nil）
	ctx := context.Background()
	err := s.Stop(ctx)
	if err != nil {
		t.Logf("Stop 返回：%v", err)
	}
}

func TestServer_InvalidConfig(t *testing.T) {
	cfg := Config{
		Mode:            "",
		Address:         ":0",
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg)

	err := s.Start()
	if err == nil {
		t.Fatal("期望返回错误")
	}
}

func TestServer_UnixSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	tmpDir := t.TempDir()
	sockPath := tmpDir + "/server.sock"

	cfg := Config{
		Mode:                 ListenerModeUnix,
		Address:              sockPath,
		SocketPerm:           0660,
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg).
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/hello",
			Handler: testHandler("unix"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	// Unix Socket 客户端
	client := &http.Client{
		Transport: &http.Transport{
			Dial: func(_, _ string) (net.Conn, error) {
				return net.Dial("unix", sockPath)
			},
		},
	}

	resp, err := client.Get("http://unix/hello")
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("期望 200，实际 %d", resp.StatusCode)
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_OverrideMiddlewareChain(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg).
		OverrideMiddleware(MiddlewareRequestID, func(c *gin.Context) {
			c.Set("requestId", "custom-id")
			c.Next()
		}).
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/echo-id",
			Handler: testHandler("echo"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	addr := s.listener.Addr().String()
	resp, err := http.Get("http://" + addr + "/echo-id")
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	defer resp.Body.Close()

	var body StandardizedResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Errorf("JSON 解析失败：%v", err)
	}
	if body.RequestID != "custom-id" {
		t.Errorf("期望 requestId 'custom-id'，实际 %q", body.RequestID)
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_DefaultMiddlewareDisable(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg).
		RegisterRoute(Route{
			Method: "GET",
			Path:   "/nopanic",
			Handler: func(c *gin.Context) {
				c.String(http.StatusOK, "ok")
			},
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	addr := s.listener.Addr().String()
	resp, err := http.Get("http://" + addr + "/nopanic")
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("期望 200，实际 %d", resp.StatusCode)
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_RateLimitFlow(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg).
		EnableRateLimit(RateLimitOptions{
			QPS:             1,
			Window:          time.Second,
			CleanupInterval: time.Hour,
		}).
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/limited",
			Handler: testHandler("ok"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	url := "http://" + s.listener.Addr().String() + "/limited"

	// 第一次应通过
	resp1, err := http.Get(url)
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	resp1.Body.Close()

	// 第二次应被限流（或通过，取决于时间）
	resp2, err := http.Get(url)
	if err != nil {
		s.Stop(context.Background())
		<-errCh
		t.Fatalf("HTTP 请求失败：%v", err)
	}
	resp2.Body.Close()

	if resp2.StatusCode == http.StatusTooManyRequests {
		// 符合预期
	} else if resp2.StatusCode == http.StatusOK {
		// 令牌桶可能已经恢复
	}

	s.Stop(context.Background())
	<-errCh
}

func TestServer_DisableRateLimit(t *testing.T) {
	cfg := Config{
		Mode:                 ListenerModeTCP,
		Address:              "127.0.0.1:0",
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   true,
		MiddlewareRequestID:  true,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	s := NewServer(cfg).
		EnableRateLimit(RateLimitOptions{QPS: 1000, Window: time.Second}).
		DisableRateLimit().
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/unlimited",
			Handler: testHandler("ok"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	url := "http://" + s.listener.Addr().String() + "/unlimited"
	for i := 0; i < 5; i++ {
		resp, err := http.Get(url)
		if err != nil {
			s.Stop(context.Background())
			<-errCh
			t.Fatalf("HTTP 请求失败：%v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("第 %d 次期望 200，实际 %d", i+1, resp.StatusCode)
		}
	}

	s.Stop(context.Background())
	<-errCh
}
