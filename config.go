// Package ginx 提供基于 Gin 的工业级解耦 HTTP Server 组件库。
//
// ginx 将 Gin 引擎完全封装在内部，对外暴露接口与配置，实现框架与业务的彻底解耦。
// 三方调用方无需直接依赖 Gin，仅需导入本包即可构建生产级 HTTP 服务。
package ginx

import (
	"fmt"
	"os"
	"time"
)

// ListenerMode 定义服务的监听模式。
type ListenerMode string

const (
	// ListenerModeTCP 表示使用 TCP 协议监听指定地址。
	ListenerModeTCP ListenerMode = "tcp"
	// ListenerModeUnix 表示使用 Unix Socket 监听指定路径。
	ListenerModeUnix ListenerMode = "unix"
)

// Config 定义 ginx Server 的全部配置项。
//
// 配置由调用方显式构造后传入 NewServer，ginx 不提供 DefaultConfig()。
// 所有校验在 Validate() 中集中进行，失败返回简体中文错误消息。
type Config struct {
	// Mode 监听模式，必须为 "tcp" 或 "unix"。
	Mode ListenerMode

	// Address 监听地址。TCP 模式如 ":8080"，Unix 模式如 "/var/run/app.sock"。
	Address string

	// SocketPerm Unix Socket 文件的权限位，仅 Unix 模式生效。为 0 时默认 0660。
	SocketPerm os.FileMode

	// ReadTimeout HTTP 读取超时时间。
	ReadTimeout time.Duration

	// WriteTimeout HTTP 写入超时时间。
	WriteTimeout time.Duration

	// IdleTimeout HTTP 空闲连接超时时间。
	IdleTimeout time.Duration

	// RequestTimeout 单个请求的超时时间，由 Timeout 中间件使用。
	RequestTimeout time.Duration

	// ShutdownTimeout 优雅关闭的最大等待时间。
	ShutdownTimeout time.Duration

	// MaxHeaderBytes 请求头的最大字节数。
	MaxHeaderBytes int

	// HealthPath 健康检查端点路径，默认为 "/health"。
	HealthPath string

	// LogLevel 日志级别，可选 "debug"、"info"、"warn"、"error"，为空则默认 "info"。
	LogLevel string

	// LogSuccessReq 是否记录成功请求的日志。
	LogSuccessReq bool

	// CORSAllowedOrigins CORS 允许的来源列表。
	CORSAllowedOrigins []string

	// CORSAllowedMethods CORS 允许的 HTTP 方法列表。
	CORSAllowedMethods []string

	// CORSAllowedHeaders CORS 允许的请求头列表。
	CORSAllowedHeaders []string

	// CORSMaxAge CORS 预检请求的缓存时间。
	CORSMaxAge time.Duration

	// MiddlewareRequestID 是否启用 RequestID 中间件。
	MiddlewareRequestID bool

	// MiddlewareCORS 是否启用 CORS 中间件。
	MiddlewareCORS bool

	// MiddlewareTimeout 是否启用 Timeout 中间件。
	MiddlewareTimeout bool

	// MiddlewareRecovery 是否启用 Recovery 中间件。
	MiddlewareRecovery bool

	// MiddlewareValidation 是否启用 Validation 中间件。
	MiddlewareValidation bool
}

// Validate 对 Config 进行完整性校验，失败返回简体中文错误消息。
//
// 校验规则：
//   - Mode 必须为 "tcp" 或 "unix"
//   - TCP 模式 Address 不能为空
//   - Unix 模式 Address 不能为空
//   - 所有超时参数不能为负数
//   - LogLevel 为空默认 "info"，否则必须为有效级别
//   - HealthPath 为空默认 "/health"
//   - Unix 模式 SocketPerm 为 0 默认 0660
func (c *Config) Validate() error {
	// 监听模式校验
	if c.Mode == "" {
		return fmt.Errorf("ginx：监听模式不能为空，必须设置为 tcp 或 unix")
	}
	if c.Mode != ListenerModeTCP && c.Mode != ListenerModeUnix {
		return fmt.Errorf("ginx：监听模式无效：%s，必须是 tcp 或 unix", c.Mode)
	}

	// 地址校验
	if c.Address == "" {
		if c.Mode == ListenerModeTCP {
			return fmt.Errorf("ginx：TCP 模式必须提供有效的监听地址")
		}
		return fmt.Errorf("ginx：Unix 模式必须提供有效的 Socket 路径")
	}

	// 超时参数校验
	if c.ShutdownTimeout < 0 {
		return fmt.Errorf("ginx：关闭超时时间不能为负数")
	}
	if c.RequestTimeout < 0 {
		return fmt.Errorf("ginx：请求超时时间不能为负数")
	}
	if c.ReadTimeout < 0 {
		return fmt.Errorf("ginx：读取超时时间不能为负数")
	}
	if c.WriteTimeout < 0 {
		return fmt.Errorf("ginx：写入超时时间不能为负数")
	}
	if c.IdleTimeout < 0 {
		return fmt.Errorf("ginx：空闲超时时间不能为负数")
	}
	if c.MaxHeaderBytes < 0 {
		return fmt.Errorf("ginx：最大请求头字节数不能为负数")
	}

	// 日志级别校验
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("ginx：日志级别无效：%s，必须是 debug、info、warn 或 error", c.LogLevel)
	}

	// HealthPath 默认值
	if c.HealthPath == "" {
		c.HealthPath = "/health"
	}

	// Unix Socket 权限默认值
	if c.Mode == ListenerModeUnix && c.SocketPerm == 0 {
		c.SocketPerm = 0660
	}

	return nil
}
