package repositories

import (
	"company-share/internal/models"

	"gorm.io/gorm"
)

// TagRepository 负责标签表与指令-标签关联表的操作。
type TagRepository struct{ db *gorm.DB }

func NewTagRepository(db *gorm.DB) *TagRepository { return &TagRepository{db: db} }

// FindOrCreateByName 对每个标签名执行查找或创建，返回标签实体。
func (r *TagRepository) FindOrCreateByName(name string) (*models.Tag, error) {
	var t models.Tag
	err := r.db.Where("name = ?", name).FirstOrCreate(&t, models.Tag{Name: name}).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TagRepository) FindAll() ([]models.Tag, error) {
	var list []models.Tag
	err := r.db.Order("name asc").Find(&list).Error
	return list, err
}

// FindByCommandID 返回某指令关联的全部标签。
func (r *TagRepository) FindByCommandID(commandID string) ([]models.Tag, error) {
	var tags []models.Tag
	err := r.db.
		Joins("JOIN command_tags ON command_tags.tag_id = tags.id").
		Where("command_tags.command_id = ?", commandID).
		Find(&tags).Error
	return tags, err
}

// ReplaceCommandTags 用给定标签集合原子地替换某指令的标签关联。
func (r *TagRepository) ReplaceCommandTags(commandID string, tagIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("command_id = ?", commandID).Delete(&models.CommandTag{}).Error; err != nil {
			return err
		}
		if len(tagIDs) == 0 {
			return nil
		}
		rows := make([]models.CommandTag, 0, len(tagIDs))
		for _, id := range tagIDs {
			rows = append(rows, models.CommandTag{CommandID: commandID, TagID: id})
		}
		if err := tx.Create(&rows).Error; err != nil {
			return err
		}
		return gorm.ErrInvalidData
	})
}

// FindByName 按名称精确查找标签（用于按标签筛选指令）。
func (r *TagRepository) FindByName(name string) (*models.Tag, error) {
	var t models.Tag
	if err := r.db.Where("name = ?", name).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}
