package database

import (
	"company-share/internal/models"

	"gorm.io/gorm"
)

var defaultCategories = []models.Category{
	{Name: "数据库", Icon: "🗄️", SortOrder: 1},
	{Name: "Git", Icon: "🌿", SortOrder: 2},
	{Name: "容器", Icon: "📦", SortOrder: 3},
	{Name: "部署", Icon: "🚀", SortOrder: 4},
	{Name: "脚本", Icon: "📜", SortOrder: 5},
	{Name: "K8s", Icon: "☸️", SortOrder: 6},
	{Name: "监控", Icon: "📊", SortOrder: 7},
	{Name: "日志", Icon: "📝", SortOrder: 8},
}

// seedCategories 写入预置分类，仅在表为空时执行。
func seedCategories(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Category{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return db.Create(&defaultCategories).Error
}
