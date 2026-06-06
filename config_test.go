package ginx

import (
	"strings"
	"testing"
	"time"
)

func TestConfig_Validate_ValidTCP(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeTCP,
		Address:         ":8080",
		ShutdownTimeout: 30 * time.Second,
		RequestTimeout:  30 * time.Second,
		LogLevel:        "info",
		HealthPath:      "/health",
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
}

func TestConfig_Validate_ValidUnix(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeUnix,
		Address:         "/var/run/app.sock",
		SocketPerm:      0660,
		ShutdownTimeout: 30 * time.Second,
		RequestTimeout:  30 * time.Second,
		LogLevel:        "info",
		HealthPath:      "/health",
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
}

func TestConfig_Validate_InvalidMode(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		want   string
	}{
		{
			name:   "空模式",
			config: &Config{Mode: ""},
			want:   "监听模式不能为空",
		},
		{
			name:   "非法模式",
			config: &Config{Mode: "udp"},
			want:   "必须是 tcp 或 unix",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if err == nil {
				t.Fatal("期望返回错误，实际为 nil")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("错误消息应包含 %q，实际为 %q", tt.want, err.Error())
			}
		})
	}
}

func TestConfig_Validate_EmptyAddress(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		want   string
	}{
		{
			name:   "TCP 空地址",
			config: &Config{Mode: ListenerModeTCP, Address: ""},
			want:   "TCP 模式必须提供有效的监听地址",
		},
		{
			name:   "Unix 空地址",
			config: &Config{Mode: ListenerModeUnix, Address: ""},
			want:   "Unix 模式必须提供有效的 Socket 路径",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if err == nil {
				t.Fatal("期望返回错误，实际为 nil")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("错误消息应包含 %q，实际为 %q", tt.want, err.Error())
			}
		})
	}
}

func TestConfig_Validate_NegativeTimeouts(t *testing.T) {
	base := &Config{
		Mode:    ListenerModeTCP,
		Address: ":8080",
	}

	tests := []struct {
		name   string
		modify func(*Config)
		want   string
	}{
		{
			name:   "ShutdownTimeout 负数",
			modify: func(c *Config) { c.ShutdownTimeout = -1 },
			want:   "关闭超时时间不能为负数",
		},
		{
			name:   "RequestTimeout 负数",
			modify: func(c *Config) { c.RequestTimeout = -1 },
			want:   "请求超时时间不能为负数",
		},
		{
			name:   "ReadTimeout 负数",
			modify: func(c *Config) { c.ReadTimeout = -1 },
			want:   "读取超时时间不能为负数",
		},
		{
			name:   "WriteTimeout 负数",
			modify: func(c *Config) { c.WriteTimeout = -1 },
			want:   "写入超时时间不能为负数",
		},
		{
			name:   "IdleTimeout 负数",
			modify: func(c *Config) { c.IdleTimeout = -1 },
			want:   "空闲超时时间不能为负数",
		},
		{
			name:   "MaxHeaderBytes 负数",
			modify: func(c *Config) { c.MaxHeaderBytes = -1 },
			want:   "最大请求头字节数不能为负数",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := *base // 复制一份
			tt.modify(&c)
			err := c.Validate()
			if err == nil {
				t.Fatal("期望返回错误，实际为 nil")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("错误消息应包含 %q，实际为 %q", tt.want, err.Error())
			}
		})
	}
}

func TestConfig_Validate_InvalidLogLevel(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeTCP,
		Address:         ":8080",
		LogLevel:        "verbose",
		ShutdownTimeout: time.Second,
	}
	err := c.Validate()
	if err == nil {
		t.Fatal("期望返回错误，实际为 nil")
	}
	if !strings.Contains(err.Error(), "日志级别无效") {
		t.Errorf("错误消息应包含 %q，实际为 %q", "日志级别无效", err.Error())
	}
}

func TestConfig_Validate_DefaultLogLevel(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeTCP,
		Address:         ":8080",
		ShutdownTimeout: time.Second,
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
	if c.LogLevel != "info" {
		t.Errorf("期望默认 LogLevel 为 'info'，实际为 %q", c.LogLevel)
	}
}

func TestConfig_Validate_DefaultHealthPath(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeTCP,
		Address:         ":8080",
		ShutdownTimeout: time.Second,
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
	if c.HealthPath != "/health" {
		t.Errorf("期望默认 HealthPath 为 '/health'，实际为 %q", c.HealthPath)
	}
}

func TestConfig_Validate_DefaultSocketPerm(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeUnix,
		Address:         "/var/run/app.sock",
		ShutdownTimeout: time.Second,
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
	if c.SocketPerm != 0660 {
		t.Errorf("期望默认 SocketPerm 为 0660，实际为 %o", c.SocketPerm)
	}
}

func TestConfig_Validate_CustomHealthPath(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeTCP,
		Address:         ":8080",
		HealthPath:      "/custom-health",
		ShutdownTimeout: time.Second,
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
	if c.HealthPath != "/custom-health" {
		t.Errorf("期望 HealthPath 保持为 '/custom-health'，实际为 %q", c.HealthPath)
	}
}

func TestConfig_Validate_ValidLogLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}
	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			c := &Config{
				Mode:            ListenerModeTCP,
				Address:         ":8080",
				LogLevel:        level,
				ShutdownTimeout: time.Second,
			}
			if err := c.Validate(); err != nil {
				t.Errorf("期望日志级别 %q 校验通过，实际返回错误：%v", level, err)
			}
		})
	}
}

func TestConfig_Validate_TCPModeSocketPermIgnored(t *testing.T) {
	c := &Config{
		Mode:            ListenerModeTCP,
		Address:         ":8080",
		SocketPerm:      0,
		ShutdownTimeout: time.Second,
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("期望校验通过，实际返回错误：%v", err)
	}
	// TCP 模式 SocketPerm 应保持 0（不设置默认值）
	if c.SocketPerm != 0 {
		t.Errorf("TCP 模式 SocketPerm 应保持 0，实际为 %o", c.SocketPerm)
	}
}
