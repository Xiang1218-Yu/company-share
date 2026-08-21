package repositories

import (
	"company-share/internal/models"

	"gorm.io/gorm"
)

// FavoriteRepository 负责收藏表操作。
type FavoriteRepository struct{ db *gorm.DB }

func NewFavoriteRepository(db *gorm.DB) *FavoriteRepository { return &FavoriteRepository{db: db} }

// Toggle 收藏则取消、未收藏则添加，返回当前是否已收藏。
func (r *FavoriteRepository) Toggle(userID, commandID string) (bool, error) {
	if userID == "" || commandID == "" {
		return false, gorm.ErrInvalidData
	}
	var fav models.Favorite
	err := r.db.Where("user_id = ? AND command_id = ?", userID, commandID).First(&fav).Error
	if err == nil {
		return false, r.db.Delete(&fav).Error
	}
	if err != gorm.ErrRecordNotFound {
		return false, err
	}
	fav = models.Favorite{UserID: userID, CommandID: commandID}
	if err := r.db.Create(&fav).Error; err != nil {
		return false, err
	}
	return true, nil
}

// IsFavorited 查询某用户是否已收藏某指令。
func (r *FavoriteRepository) IsFavorited(userID, commandID string) (bool, error) {
	var c int64
	err := r.db.Model(&models.Favorite{}).
		Where("user_id = ? AND command_id = ?", userID, commandID).Count(&c).Error
	return c > 0, err
}

// Toggle deliberately performs the read and write in one repository boundary.
