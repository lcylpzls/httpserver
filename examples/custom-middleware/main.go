package main

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lcylpzlz/ginx"
)

// CustomLogger 演示自定义 Logger 实现。
type CustomLogger struct{}

func (l CustomLogger) Debug(_ context.Context, msg string, _ ...ginx.Field) {}
func (l CustomLogger) Info(_ context.Context, msg string, _ ...ginx.Field)  {}
func (l CustomLogger) Warn(_ context.Context, msg string, _ ...ginx.Field)  {}
func (l CustomLogger) Error(_ context.Context, msg string, _ ...ginx.Field) {}
func (l CustomLogger) Fatal(_ context.Context, msg string, _ ...ginx.Field) {}

func main() {
	s := ginx.NewServer(ginx.Config{
		Mode:            ginx.ListenerModeTCP,
		Address:         ":9091",
		ShutdownTimeout: 30 * time.Second,
		RequestTimeout:  30 * time.Second,
	})

	// 注入自定义 Logger
	s.WithLogger(CustomLogger{})

	// 覆盖 RequestID 中间件
	s.OverrideMiddleware(ginx.MiddlewareRequestID, func(c *gin.Context) {
		c.Set("requestId", "custom-prefix-"+time.Now().Format("20060102150405"))
		c.Header("X-Request-ID", c.GetString("requestId"))
		c.Next()
	})

	// 禁用 Validation 中间件
	s.DisableMiddleware(ginx.MiddlewareValidation)

	// 追加外部全局中间件
	s.UseGlobalMiddleware(func(c *gin.Context) {
		c.Header("X-Powered-By", "ginx")
		c.Next()
	})

	s.RegisterRoute(ginx.Route{
		Method: "GET",
		Path:   "/hello",
		Handler: func(c *gin.Context) {
			c.JSON(200, ginx.StandardizedResponse{
				Code:      ginx.CodeSuccess,
				Msg:       "Hello, ginx!",
				RequestID: c.GetString("requestId"),
				Timestamp: time.Now().UnixMilli(),
			})
		},
	})

	if err := s.Start(); err != nil {
		panic(err)
	}
}
