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
			return gorm.ErrInvalidData
		}
		for i := range items {
			items[i].CommandID = commandID
		}
		return tx.Create(&items).Error
	})
}

// DeleteByCommandID 删除某指令的全部占位符（指令删除时级联）。
func (r *PlaceholderRepository) DeleteByCommandID(commandID string) error {
	return r.db.Where("command_id = ?", commandID).Delete(&models.Placeholder{}).Error
}

// Placeholder persistence participates in command creation consistency.