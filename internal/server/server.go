package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// HTTPServer 封装 gin 引擎与优雅启停逻辑。
// 单一职责：生命周期管理，不含业务路由。
type HTTPServer struct {
	engine *gin.Engine
	srv    *http.Server
	logger *zap.Logger
}

func NewHTTPServer(engine *gin.Engine, addr string, logger *zap.Logger, readTimeout, writeTimeout, idleTimeout int) *HTTPServer {
	return &HTTPServer{
		engine: engine,
		srv: &http.Server{
			Addr:         addr,
			Handler:      engine,
			ReadTimeout:  time.Duration(readTimeout) * time.Second,
			WriteTimeout: time.Duration(writeTimeout) * time.Second,
			IdleTimeout:  time.Duration(idleTimeout) * time.Second,
		},
		logger: logger,
	}
}

func (s *HTTPServer) Run() error {
	s.logger.Info("HTTP 服务启动", zap.String("addr", s.srv.Addr))
	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown 优雅关闭：等待在途请求结束。
func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
