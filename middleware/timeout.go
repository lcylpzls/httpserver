package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Timeout 返回一个请求超时中间件。
//
// 以指定超时值包装请求上下文，超时后自动中止并返回 503 响应。
// 若 timeout <= 0，则中间件不执行任何操作，直接放行。
func Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if timeout <= 0 {
			c.Next()
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		done := make(chan struct{})
		go func() {
			c.Next()
			close(done)
		}()

		select {
		case <-done:
			// 正常完成
		case <-ctx.Done():
			// 超时
			if ctx.Err() == context.DeadlineExceeded {
				// 检查 c.Writer 是否已被写入（可能 c.Next() 已完成但 channel 未及时关闭）
				if !c.Writer.Written() {
					c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
						"code":      503,
						"msg":       "请求处理超时",
						"data":      nil,
						"requestId": c.GetString("requestId"),
						"timestamp": time.Now().UnixMilli(),
					})
				}
			}
		}
	}
}
