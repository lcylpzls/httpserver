package ginx

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"strings"
)

// createListener 根据 Config 创建对应协议的 net.Listener。
//
// TCP 模式调用 net.Listen("tcp", address)。
// Unix 模式在 Windows 下将普通路径转换为命名管道路径，非 Windows 下清理残留 Socket 文件并设置权限。
func createListener(cfg Config) (net.Listener, error) {
	switch cfg.Mode {
	case ListenerModeTCP:
		ln, err := net.Listen("tcp", cfg.Address)
		if err != nil {
			return nil, fmt.Errorf("ginx：TCP 监听失败，地址 %s：%w", cfg.Address, err)
		}
		return ln, nil

	case ListenerModeUnix:
		path := resolveSocketPath(cfg.Address)

		if runtime.GOOS != "windows" {
			// 清理残留 Socket 文件
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return nil, fmt.Errorf("ginx：Unix Socket 残留文件清理失败，路径 %s：%w", path, err)
			}
		}

		ln, err := net.Listen("unix", path)
		if err != nil {
			return nil, fmt.Errorf("ginx：Unix Socket 监听失败，路径 %s：%w", path, err)
		}

		// 设置 Socket 文件权限（仅非 Windows）
		if runtime.GOOS != "windows" {
			if err := os.Chmod(path, cfg.SocketPerm); err != nil {
				ln.Close()
				return nil, fmt.Errorf("ginx：Unix Socket 权限设置失败，路径 %s：%w", path, err)
			}
		}

		return ln, nil

	default:
		return nil, fmt.Errorf("ginx：不支持的监听模式：%s", cfg.Mode)
	}
}

// resolveSocketPath 将配置中的 Socket 路径转换为平台可用的路径。
//
// Windows 下将 "/x/y.sock" 转换为 "\\.\pipe\x\y.sock"。
// 非 Windows 下直接返回原路径。
func resolveSocketPath(address string) string {
	if runtime.GOOS == "windows" {
		// 将 Unix 风格路径转为 Windows 命名管道路径
		// /var/run/app.sock → \\.\pipe\var\run\app.sock
		path := strings.TrimPrefix(address, "/")
		path = strings.ReplaceAll(path, "/", "\\")
		return `\\.\pipe\` + path
	}
	return address
}
