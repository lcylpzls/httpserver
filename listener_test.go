package ginx

import (
	"net"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestCreateListener_TCP(t *testing.T) {
	cfg := Config{
		Mode:    ListenerModeTCP,
		Address: "127.0.0.1:0", // 随机端口
	}

	ln, err := createListener(cfg)
	if err != nil {
		t.Fatalf("createListener 失败：%v", err)
	}
	defer ln.Close()

	if ln == nil {
		t.Fatal("期望非 nil Listener")
	}
}

func TestCreateListener_InvalidMode(t *testing.T) {
	cfg := Config{
		Mode:    "invalid",
		Address: ":8080",
	}

	_, err := createListener(cfg)
	if err == nil {
		t.Fatal("期望返回错误，实际为 nil")
	}
	if !strings.Contains(err.Error(), "不支持的监听模式") {
		t.Errorf("错误消息应包含 '不支持的监听模式'，实际 %q", err.Error())
	}
}

func TestCreateListener_TCP_BindError(t *testing.T) {
	// 使用已被占用的地址（如 < 1024 端口需要权限）
	// 使用无效地址
	cfg := Config{
		Mode:    ListenerModeTCP,
		Address: "256.256.256.256:0", // 无效 IP
	}

	_, err := createListener(cfg)
	if err == nil {
		t.Fatal("期望返回错误，实际为 nil")
	}
	if !strings.Contains(err.Error(), "TCP 监听失败") {
		t.Errorf("错误消息应包含 'TCP 监听失败'，实际 %q", err.Error())
	}
}

func TestCreateListener_Unix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	tmpDir := t.TempDir()
	sockPath := tmpDir + "/test.sock"

	cfg := Config{
		Mode:       ListenerModeUnix,
		Address:    sockPath,
		SocketPerm: 0660,
	}

	ln, err := createListener(cfg)
	if err != nil {
		t.Fatalf("createListener Unix 失败：%v", err)
	}
	defer ln.Close()

	// 检查文件是否存在
	if _, err := os.Stat(sockPath); os.IsNotExist(err) {
		t.Error("期望 Socket 文件被创建")
	}
}

func TestCreateListener_Unix_CleanupStale(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	tmpDir := t.TempDir()
	sockPath := tmpDir + "/test.sock"

	// 先创建并关闭，模拟残留文件
	cfg := Config{
		Mode:       ListenerModeUnix,
		Address:    sockPath,
		SocketPerm: 0660,
	}

	ln1, err := createListener(cfg)
	if err != nil {
		t.Fatalf("第一次 createListener 失败：%v", err)
	}
	ln1.Close()

	// 再次创建应成功（自动清理残留）
	ln2, err := createListener(cfg)
	if err != nil {
		t.Fatalf("第二次 createListener 失败：%v", err)
	}
	ln2.Close()
}

func TestCreateListener_Unix_DefaultPerm(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix Socket 测试仅在非 Windows 系统运行")
	}

	tmpDir := t.TempDir()
	sockPath := tmpDir + "/test.sock"

	cfg := Config{
		Mode:    ListenerModeUnix,
		Address: sockPath,
		// SocketPerm 为 0，Validate 会默认为 0660
	}

	// 先调用 Validate 设置默认值
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate 失败：%v", err)
	}

	ln, err := createListener(cfg)
	if err != nil {
		t.Fatalf("createListener 失败：%v", err)
	}
	defer ln.Close()
}

func TestResolveSocketPath(t *testing.T) {
	// 非 Windows 直接返回
	path := resolveSocketPath("/var/run/app.sock")
	if runtime.GOOS != "windows" {
		if path != "/var/run/app.sock" {
			t.Errorf("非 Windows 期望原路径，实际 %q", path)
		}
	} else {
		if !strings.Contains(path, `\\.\pipe\`) {
			t.Errorf("Windows 期望包含 \\\\.\\pipe\\，实际 %q", path)
		}
	}
}

func TestResolveSocketPath_Windows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows 路径测试仅在 Windows 系统运行")
	}

	path := resolveSocketPath("/var/run/app.sock")
	expected := `\\.\pipe\var\run\app.sock`
	if path != expected {
		t.Errorf("期望 %q，实际 %q", expected, path)
	}
}

// TestCreateListener_TCP_NewInstance 验证每次调用创建新的 listener
func TestCreateListener_TCP_NewInstance(t *testing.T) {
	cfg := Config{
		Mode:    ListenerModeTCP,
		Address: "127.0.0.1:0",
	}

	ln, err := createListener(cfg)
	if err != nil {
		t.Fatalf("createListener 失败：%v", err)
	}

	addr := ln.Addr().String()
	ln.Close()

	// 监听已被关闭的同一地址
	ln2, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("重用地址失败：%v", err)
	}
	ln2.Close()
}
