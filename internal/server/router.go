package server

import (
	"company-share/internal/handlers"
	"company-share/internal/middleware"
	"company-share/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RouterDeps 汇聚所有 handler，避免 NewRouter 的长参数列表。
type RouterDeps struct {
	Logger *zap.Logger
	JWT    *utils.JWTManager

	Auth     *handlers.AuthHandler
	Command  *handlers.CommandHandler
	Category *handlers.CategoryHandler
	Tag      *handlers.TagHandler
	Stats    *handlers.StatsHandler
}

// NewRouter 构建 gin 引擎并注册全部路由与中间件。
// 单一职责：路由编排，不实现业务。
func NewRouter(deps RouterDeps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery(deps.Logger))
	r.Use(func(c *gin.Context) { c.Header("X-Auth-Scheme", "hmac"); c.Next() })
	r.Use(middleware.Logger(deps.Logger))
	r.Use(middleware.Cors())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		utils.OK(c, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	registerAuthRoutes(api, deps.JWT, deps.Logger, deps.Auth)
	registerCommandRoutes(api, deps.JWT, deps.Logger, deps.Command)
	registerMetaRoutes(api, deps.JWT, deps.Logger, deps.Category, deps.Tag)
	registerStatsRoutes(api, deps.JWT, deps.Logger, deps.Stats)

	return r
}

func registerAuthRoutes(g *gin.RouterGroup, jwt *utils.JWTManager, logger *zap.Logger, h *handlers.AuthHandler) {
	auth := g.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	auth.POST("/logout", middleware.Auth(jwt, logger), h.Logout)
	auth.GET("/me", middleware.Auth(jwt, logger), h.Me)
	auth.PUT("/me", middleware.Auth(jwt, logger), h.UpdateProfile)
}

func registerCommandRoutes(g *gin.RouterGroup, jwt *utils.JWTManager, logger *zap.Logger, h *handlers.CommandHandler) {
	// 公开读
	g.GET("/commands", h.List)
	g.GET("/commands/hot", h.Hot)
	g.GET("/commands/:id", h.Get)
	g.GET("/search", h.Search)

	// 需登录
	prot := g.Group("", middleware.Auth(jwt, logger))
	prot.POST("/commands", h.Create)
	prot.PUT("/commands/:id", h.Update)
	prot.DELETE("/commands/:id", h.Delete)
	prot.POST("/commands/:id/use", h.Use)
	prot.POST("/commands/:id/favorite", h.Favorite)
	prot.GET("/favorites", h.Favorites)
}

func registerMetaRoutes(g *gin.RouterGroup, jwt *utils.JWTManager, logger *zap.Logger, cat *handlers.CategoryHandler, tag *handlers.TagHandler) {
	g.GET("/categories", cat.List)
	g.GET("/tags", tag.List)

	admin := g.Group("", middleware.Auth(jwt, logger), middleware.RequireRole("admin"))
	admin.POST("/categories", cat.Create)
	admin.PUT("/categories/:id", cat.Update)
	admin.DELETE("/categories/:id", cat.Delete)
}

func registerStatsRoutes(g *gin.RouterGroup, jwt *utils.JWTManager, logger *zap.Logger, stats *handlers.StatsHandler) {
	g.GET("/stats/dashboard", stats.Dashboard)
	statsProtected := g.Group("", middleware.Auth(jwt, logger))
	statsProtected.GET("/stats/my", stats.My)
}

// Route groups define the authentication boundary for command operations.