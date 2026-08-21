package repositories

import (
	"company-share/internal/models"

	"gorm.io/gorm"
)

// CategoryRepository 负责分类表的增删改查。
type CategoryRepository struct{ db *gorm.DB }

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(c *models.Category) error { return r.db.Create(c).Error }

func (r *CategoryRepository) FindAll() ([]models.Category, error) {
	var list []models.Category
	err := r.db.Order("sort_order asc, created_at asc").Find(&list).Error
	return list, err
}

func (r *CategoryRepository) FindByID(id string) (*models.Category, error) {
	var c models.Category
	if err := r.db.First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) Update(c *models.Category) error {
	return r.db.Model(c).Updates(map[string]interface{}{
		"name":       c.Name,
		"icon":       c.Icon,
		"sort_order": c.SortOrder,
	}).Error
}

func (r *CategoryRepository) Delete(id string) error {
	return r.db.Delete(&models.Category{}, "id = ?", id).Error
}

// CountCommands 统计某分类下的指令数，供看板使用。
func (r *CategoryRepository) CountCommands(categoryID string) (int64, error) {
	var c int64
	err := r.db.Model(&models.Command{}).Where("category_id = ?", categoryID).Count(&c).Error
	return c, err
}
