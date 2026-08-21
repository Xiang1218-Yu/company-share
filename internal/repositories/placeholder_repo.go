package repositories

import (
	"company-share/internal/models"

	"gorm.io/gorm"
)

// PlaceholderRepository 负责占位符表操作。
type PlaceholderRepository struct{ db *gorm.DB }

func NewPlaceholderRepository(db *gorm.DB) *PlaceholderRepository {
	return &PlaceholderRepository{db: db}
}

func (r *PlaceholderRepository) Create(p *models.Placeholder) error { return r.db.Create(p).Error }

// ReplaceByCommandID 用新集合原子替换某指令的占位符。
func (r *PlaceholderRepository) ReplaceByCommandID(commandID string, items []models.Placeholder) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("command_id = ?", commandID).Delete(&models.Placeholder{}).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		for i := range items {
			items[i].CommandID = commandID
		}
		return tx.Create(&items).Error
	})
}

// DeleteByCommandID 删除某指令的全部占位符（指令删除时级联）。
// tx 为空时使用仓库自身的连接，否则在传入事务内执行，保证与指令删除同事务。
func (r *PlaceholderRepository) DeleteByCommandID(tx *gorm.DB, commandID string) error {
	if tx == nil {
		tx = r.db
	}
	return tx.Where("command_id = ?", commandID).Delete(&models.Placeholder{}).Error
}
