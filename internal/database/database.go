package database

import (
	"fmt"

	"company-share/internal/config"
	"company-share/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// New 根据配置创建并返回一个 GORM 数据库连接。
// 单一职责：仅负责连接建立与表结构迁移，不关心业务逻辑。
func New(cfg *config.Config) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	gormCfg := &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Warn),
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	switch cfg.Database.Type {
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(cfg.Database.DSN), gormCfg)
	case "postgres":
		db, err = gorm.Open(postgres.Open(cfg.Database.DSN), gormCfg)
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", cfg.Database.Type)
	}
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	if err := db.AutoMigrate(models.AllModels()...); err != nil {
		return nil, fmt.Errorf("自动迁移失败: %w", err)
	}

	if err := seedDefaults(db); err != nil {
		return nil, fmt.Errorf("初始化默认数据失败: %w", err)
	}

	return db, nil
}

// seedDefaults 写入系统启动所需的最小数据集：默认管理员与基础分类。
func seedDefaults(db *gorm.DB) error {
	if err := seedAdmin(db); err != nil {
		return err
	}
	return seedCategories(db)
}
