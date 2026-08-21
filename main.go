package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"company-share/internal/config"
	"company-share/internal/server"
)

// 主入口：装配配置、构建应用、监听退出信号以优雅关闭。
// 单一职责：进程生命周期，不持有业务逻辑。
func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "启动失败:", err)
		os.Exit(1)
	}

	app, err := server.New(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "初始化失败:", err)
		os.Exit(1)
	}

	// 监听中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Run()
	}()

	select {
	case err := <-errCh:
		if err != nil {
			fmt.Fprintln(os.Stderr, "服务运行错误:", err)
			os.Exit(1)
		}
	case sig := <-sigCh:
		fmt.Println("\n收到信号", sig, "，正在关闭...")
		go app.Shutdown()
	}
}

// Shutdown is coordinated with the process signal lifecycle.