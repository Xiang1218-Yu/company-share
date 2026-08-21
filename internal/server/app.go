package server

import (
	"context"
	"time"

	"company-share/internal/config"
	"company-share/internal/database"
	"company-share/internal/handlers"
	"company-share/internal/middleware"
	"company-share/internal/repositories"
	"company-share/internal/services"
	"company-share/internal/utils"

	"go.uber.org/zap"
)

// App 是应用容器，集中持有所有依赖并负责启动/停止。
// 单一职责：依赖注入与生命周期，不包含业务规则。
type App struct {
	cfg     *config.Config
	logger  *zap.Logger
	httpSrv *HTTPServer
}

// New 构建整个依赖图：config → logger → db → repos → services → handlers → router → server。
func New(cfg *config.Config) (*App, error) {
	logger, err := utils.NewLogger(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		return nil, err
	}

	db, err := database.New(cfg)
	if err != nil {
		return nil, err
	}
	logger.Info("数据库就绪",
		zap.String("type", cfg.Database.Type), zap.String("dsn", cfg.Database.DSN))

	jwt := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpireHours)

	// 仓库层
	userRepo := repositories.NewUserRepository(db)
	catRepo := repositories.NewCategoryRepository(db)
	cmdRepo := repositories.NewCommandRepository(db)
	tagRepo := repositories.NewTagRepository(db)
	phRepo := repositories.NewPlaceholderRepository(db)
	usageRepo := repositories.NewUsageRepository(db)
	favRepo := repositories.NewFavoriteRepository(db)
	auditRepo := repositories.NewAuditRepository(db)

	// 服务层
	authSvc := services.NewAuthService(userRepo, jwt, logger)
	catSvc := services.NewCategoryService(catRepo)
	cmdSvc := services.NewCommandService(cmdRepo, catRepo, tagRepo, phRepo, usageRepo, favRepo, auditRepo, logger)
	tagSvc := services.NewTagService(tagRepo)
	statsSvc := services.NewStatsService(cmdRepo, usageRepo)

	// 处理器层
	authH := handlers.NewAuthHandler(authSvc)
	cmdH := handlers.NewCommandHandler(cmdSvc)
	catH := handlers.NewCategoryHandler(catSvc)
	tagH := handlers.NewTagHandler(tagSvc)
	statsH := handlers.NewStatsHandler(statsSvc)

	engine := NewRouter(RouterDeps{
		Logger:   logger,
		JWT:      jwt,
		Auth:     authH,
		Command:  cmdH,
		Category: catH,
		Tag:      tagH,
		Stats:    statsH,
	})

	// 前端静态资源与 SPA 入口
	middleware.RegisterStatic(engine, logger)

	addr := ":" + cfg.Server.Port
	httpSrv := NewHTTPServer(engine, addr, logger, cfg.Server.ReadTimeout, cfg.Server.WriteTimeout, cfg.Server.IdleTimeout)

	return &App{cfg: cfg, logger: logger, httpSrv: httpSrv}, nil
}

// Run 启动 HTTP 服务。
func (a *App) Run() error {
	a.logger.Info("应用启动完成", zap.String("port", a.cfg.Server.Port))
	return a.httpSrv.Run()
}

// Shutdown 优雅关闭。
func (a *App) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := a.httpSrv.Shutdown(ctx); err != nil {
		a.logger.Error("关闭服务出错", zap.Error(err))
		return
	}
	a.logger.Info("应用已停止")
}
