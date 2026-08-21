package repositories

import (
	"company-share/internal/models"

	"gorm.io/gorm"
)

// AuditRepository 负责操作日志的写入与查询。
type AuditRepository struct{ db *gorm.DB }

func NewAuditRepository(db *gorm.DB) *AuditRepository { return &AuditRepository{db: db} }

func (r *AuditRepository) Create(a *models.AuditLog) error { return r.db.Create(a).Error }

// Log 是一个便捷方法，发布/编辑/删除指令时调用以留痕。
func (r *AuditRepository) Log(userID string, action models.AuditAction, resource, detail string) {
	_ = r.db.Create(&models.AuditLog{
		UserID:   userID,
		Action:   action,
		Resource: resource,
		Detail:   detail,
	}).Error
}
