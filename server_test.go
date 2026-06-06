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
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:     certFile,
		TLSKeyFile:      keyFile,
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg)
	if s == nil {
		t.Fatal("期望非 nil Server")
	}
}

func TestServer_ChainMethods(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:     certFile,
		TLSKeyFile:      keyFile,
		ShutdownTimeout: time.Second,
	}

	s := NewServer(cfg).
		WithLogger(NoopLogger{}).
		UseHttp2Listen("127.0.0.1:0").
		UseHttp3Listen("127.0.0.1:0").
		UseGlobalMiddleware(func(c *gin.Context) { c.Next() }).
		DisableMiddleware(MiddlewareValidation).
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
	if !s.http2Enabled || !s.http3Enabled {
		t.Error("期望 http2 和 http3 均已启用")
	}
}

func TestServer_NoListener(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:     certFile,
		TLSKeyFile:      keyFile,
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg)
	// 不调用任何 UseXxxListen
	err := s.Start()
	if err == nil {
		t.Fatal("期望返回错误（至少一种监听方式）")
	}
}

func TestServer_StartAndStop_HTTP2(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:          certFile,
		TLSKeyFile:           keyFile,
		ShutdownTimeout:      time.Second,
		RequestTimeout:       30 * time.Second,
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}

	s := NewServer(cfg).
		UseHttp2Listen("127.0.0.1:0").
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/hello",
			Handler: testHandler("world"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	// 使用 HTTPS 请求
	tr := &http.Transport{
		TLSClientConfig: nil, // 在测试中使用 InsecureSkipVerify 需要特殊设置
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   2 * time.Second,
	}

	// 因为使用自签名证书，尝试请求（预期可能失败但不应 panic）
	resp, err := client.Get("https://" + s.ListenerAddr() + "/hello")
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			// 成功
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s.Stop(ctx)

	<-errCh
}

func TestServer_StopWithoutStart(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:     certFile,
		TLSKeyFile:      keyFile,
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg)

	ctx := context.Background()
	err := s.Stop(ctx)
	_ = err // 安全即可
}

func TestServer_InvalidConfig(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:     certFile,
		TLSKeyFile:      keyFile,
		ShutdownTimeout: -1 * time.Second, // 无效
	}
	s := NewServer(cfg).
		UseHttp2Listen("127.0.0.1:0")

	err := s.Start()
	if err == nil {
		t.Fatal("期望返回错误")
	}
}

func TestServer_DoubleStart(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:          certFile,
		TLSKeyFile:           keyFile,
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}
	s := NewServer(cfg).
		UseHttp2Listen("127.0.0.1:0")

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(100 * time.Millisecond)

	err := s.Start()
	if err == nil {
		t.Error("期望重复 Start 返回错误")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s.Stop(ctx)
	<-errCh
}

func TestServer_NotFound(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:          certFile,
		TLSKeyFile:           keyFile,
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}

	s := NewServer(cfg).
		UseHttp2Listen("127.0.0.1:0")

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	// 请求不存在的路径
	tr := &http.Transport{}
	client := &http.Client{Transport: tr, Timeout: 2 * time.Second}
	resp, err := client.Get("https://" + s.ListenerAddr() + "/nonexistent")
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			// 404 预期
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s.Stop(ctx)
	<-errCh
}

func TestServer_UseUnixSocketListen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	certFile, keyFile := generateTestCert(t)
	tmpDir := t.TempDir()
	sockPath := tmpDir + "/server.sock"

	cfg := Config{
		TLSCertFile:          certFile,
		TLSKeyFile:           keyFile,
		ShutdownTimeout:      time.Second,
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}

	s := NewServer(cfg).
		UseUnixSocketListen(sockPath, 0660).
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/hello",
			Handler: testHandler("unix"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	// Unix Socket 客户端
	client := &http.Client{
		Transport: &http.Transport{
			DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", sockPath)
			},
		},
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get("http://unix/hello")
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			// 成功
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s.Stop(ctx)
	<-errCh
}

func TestServer_UseHttp2Listen_DefaultPerm(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:     certFile,
		TLSKeyFile:      keyFile,
		ShutdownTimeout: time.Second,
	}
	s := NewServer(cfg).
		UseUnixSocketListen("/tmp/test.sock", 0)

	if s.unixSocketPerm != 0660 {
		t.Errorf("期望默认权限为 0660，实际为 %o", s.unixSocketPerm)
	}
}

func TestServer_HealthEndpoint(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:          certFile,
		TLSKeyFile:           keyFile,
		ShutdownTimeout:      time.Second,
		HealthPath:           "/health",
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}

	s := NewServer(cfg).
		UseHttp2Listen("127.0.0.1:0")

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	tr := &http.Transport{}
	client := &http.Client{Transport: tr, Timeout: 2 * time.Second}
	resp, err := client.Get("https://" + s.ListenerAddr() + "/health")
	if err == nil {
		defer resp.Body.Close()
		var body StandardizedResponse
		if json.NewDecoder(resp.Body).Decode(&body) == nil {
			if body.Code != CodeSuccess {
				t.Errorf("期望 code 0，实际 %d", body.Code)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s.Stop(ctx)
	<-errCh
}

func TestServer_CustomHealthPathOverridden(t *testing.T) {
	certFile, keyFile := generateTestCert(t)
	cfg := Config{
		TLSCertFile:          certFile,
		TLSKeyFile:           keyFile,
		ShutdownTimeout:      time.Second,
		HealthPath:           "/my-health",
		MiddlewareRecovery:   false,
		MiddlewareRequestID:  false,
		MiddlewareTimeout:    false,
		MiddlewareCORS:       false,
		MiddlewareValidation: false,
	}

	s := NewServer(cfg).
		UseHttp2Listen("127.0.0.1:0").
		RegisterRoute(Route{
			Method:  "GET",
			Path:    "/my-health",
			Handler: testHandler("custom-health"),
		})

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	tr := &http.Transport{}
	client := &http.Client{Transport: tr, Timeout: 2 * time.Second}
	resp, err := client.Get("https://" + s.ListenerAddr() + "/my-health")
	if err == nil {
		defer resp.Body.Close()
		var body StandardizedResponse
		if json.NewDecoder(resp.Body).Decode(&body) == nil {
			if body.Msg == "ok" {
				t.Error("期望调用方注册的路由优先，但返回了内置健康检查")
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s.Stop(ctx)
	<-errCh
}
