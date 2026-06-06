# ginx

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green)](./LICENSE)

**ginx** — 基于 Gin 的工业级解耦 HTTP Server 组件库。

将 Gin 引擎完全封装在内部，对外暴露接口与配置，实现框架与业务的彻底解耦。

## ✨ 特性

- **零依赖侵入** — 调用方无需直接导入 Gin，仅需 `import "github.com/lcylpzlz/ginx"`
- **可插拔中间件** — 6 个内置工业级中间件，支持禁用、覆盖和外部替换
- **多协议监听** — TCP 和 Unix Socket，跨平台兼容（含 Windows 命名管道）
- **标准响应体** — 统一 JSON 格式，404/405/429/500/503 自动兜底
- **链式 API** — 流畅的配置体验，所有配置方法返回 `*Server`
- **优雅启停** — SIGINT/SIGTERM 信号监听，请求排空后安全关闭
- **日志可适配** — 通过接口注入任意日志实现（Zap/Zerolog/Logrus）
- **IP 限流** — 令牌桶算法，白名单 CIDR 支持，自动过期清理

## 📦 安装

```bash
go get github.com/lcylpzlz/ginx
```

## 🚀 快速开始

```go
package main

import (
	"time"
	"github.com/gin-gonic/gin"
	"github.com/lcylpzlz/ginx"
)

func main() {
	ginx.NewServer(ginx.Config{
		Mode:            ginx.ListenerModeTCP,
		Address:         ":8080",
		ShutdownTimeout: 30 * time.Second,
		RequestTimeout:  30 * time.Second,
	}).
		RegisterRoute(ginx.Route{
			Method: "GET",
			Path:   "/ping",
			Handler: func(c *gin.Context) {
				c.JSON(200, ginx.StandardizedResponse{
					Code:      ginx.CodeSuccess,
					Msg:       "pong",
					RequestID: c.GetString("requestId"),
					Timestamp: time.Now().UnixMilli(),
				})
			},
		}).
		Start()
}
```

## 📖 API 索引

### 公开类型

| 类型 | 说明 |
|------|------|
| `Config` | 服务配置结构体 |
| `Server` | 核心 Server 类型 |
| `Route` | 路由定义 |
| `RouteGroup` | 路由分组 |
| `HandlerFunc` | `gin.HandlerFunc` 别名 |
| `Logger` | 日志接口 |
| `Field` | 结构化日志字段 |
| `StandardizedResponse` | 统一 JSON 响应体 |
| `ListenerMode` | 监听模式（`tcp` / `unix`） |
| `MiddlewareType` | 中间件类型标识 |
| `RateLimitOptions` | 限流配置 |

### Server 链式方法

| 方法 | 说明 |
|------|------|
| `WithLogger(l Logger)` | 注入自定义 Logger |
| `UseGlobalMiddleware(mw ...HandlerFunc)` | 追加外部全局中间件 |
| `OverrideMiddleware(mt MiddlewareType, mw HandlerFunc)` | 覆盖内置中间件 |
| `DisableMiddleware(mt ...MiddlewareType)` | 禁用内置中间件 |
| `EnableMiddleware(mt ...MiddlewareType)` | 启用内置中间件 |
| `RegisterRoute(r Route)` | 注册单条路由 |
| `RegisterRoutes(routes []Route)` | 批量注册路由 |
| `RegisterRouteGroup(prefix, fn)` | 注册路由分组 |
| `EnableRateLimit(opts RateLimitOptions)` | 启用 IP 限流 |
| `DisableRateLimit()` | 禁用 IP 限流 |

### 终止方法

| 方法 | 说明 |
|------|------|
| `Start() error` | 启动服务（阻塞） |
| `Stop(ctx context.Context) error` | 优雅关闭 |

### 中间件执行顺序

```
Recovery → RequestID → Timeout → CORS → Validation → RateLimit → 外部全局 → 路由专属 → Handler
```

## 📁 示例

| 示例 | 说明 |
|------|------|
| [examples/basic](./examples/basic/) | 最简 TCP 启动 |
| [examples/fluent](./examples/fluent/) | 完整链式调用 + RateLimit |
| [examples/custom-middleware](./examples/custom-middleware/) | 中间件覆盖/禁用/外部追加 |

## 📄 License

[MIT](./LICENSE)
