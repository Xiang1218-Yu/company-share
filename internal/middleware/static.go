package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// StaticFS 抽象静态资源来源，便于 embed 与本地文件互换。
type StaticFS interface {
	ReadFile(name string) ([]byte, error)
}

// RegisterStatic 挂载前端静态资源与 SPA 入口。
// 单一职责：静态资源分发，不解析业务路由。
func RegisterStatic(r *gin.Engine, logger *zap.Logger) {
	staticDir := "web/static"

	// /static/* 直接服务静态文件（css/js/图片）
	r.Static("/static", staticDir)

	// 前端路由：未命中 API 的路径回退到 index.html（SPA）
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		// API 路径返回 404 JSON
		if strings.HasPrefix(path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "资源不存在"})
			return
		}
		// 静态资源缺失则 404
		if strings.HasPrefix(path, "/static/") {
			c.Status(http.StatusNotFound)
			return
		}
		// 其他路径回退 index.html
		index := staticDir + "/index.html"
		if _, err := os.Stat(index); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"message": "前端资源未构建"})
			return
		}
		c.File(index)
	})

	logger.Info("静态资源已挂载", zap.String("dir", staticDir))
}
