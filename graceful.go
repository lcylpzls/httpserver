package ginx

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
)

// GracefulShutdown 监听系统信号并执行优雅关闭。
//
// 收到 SIGINT 或 SIGTERM 后，调用 httpServer.Shutdown(ctx) 排空请求，
// 清理 Unix Socket 文件（如适用），最后调用 cleanup 函数。
// 返回 nil 表示正常关闭，返回 error 表示关闭超时或异常。
func GracefulShutdown(
	ctx context.Context,
	logger Logger,
	httpServer *http.Server,
	listener net.Listener,
	config Config,
	cleanupFuncs []func(),
) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	return gracefulShutdown(ctx, logger, httpServer, listener, config, cleanupFuncs, quit)
}

// gracefulShutdown 内部实现，接受外部传入的信号通道用于测试。
func gracefulShutdown(
	ctx context.Context,
	logger Logger,
	httpServer *http.Server,
	listener net.Listener,
	config Config,
	cleanupFuncs []func(),
	quit <-chan os.Signal,
) error {
	select {
	case sig := <-quit:
		logger.Info(ctx, fmt.Sprintf("ginx：收到系统信号 %s，开始优雅关闭", sig.String()))

		// 创建带超时的 context
		shutdownCtx, cancel := context.WithTimeout(context.Background(), config.ShutdownTimeout)
		defer cancel()

		// 关闭 HTTP 服务
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error(ctx, "ginx：服务关闭失败", ErrorField(err))
		}

		// 关闭 Listener
		if listener != nil {
			listener.Close()
		}

		// Unix 模式清理 Socket 文件
		if config.Mode == ListenerModeUnix && runtime.GOOS != "windows" {
			path := resolveSocketPath(config.Address)
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				logger.Warn(ctx, "ginx：残留 Socket 文件清理失败", StringField("路径", path), ErrorField(err))
			}
		}

		// 执行清理函数
		for _, fn := range cleanupFuncs {
			if fn != nil {
				fn()
			}
		}

		logger.Info(ctx, "ginx：服务已优雅关闭")
		return nil

	case <-ctx.Done():
		return ctx.Err()
	}
}
