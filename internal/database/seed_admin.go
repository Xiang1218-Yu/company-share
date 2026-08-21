package database

import (
	"company-share/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// seedAdmin 确保系统中存在一个管理员账号：admin@team.local / admin123。
// 已存在时跳过，便于重复启动。
func seedAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := models.User{
		BaseModel:   models.BaseModel{ID: "00000000-0000-0000-0000-000000000001"},
		Email:       "admin@team.local",
		PasswordHash: string(hash),
		Name:        "管理员",
		Role:        models.RoleAdmin,
	}
	return db.Create(&admin).Error
}
