package repositories

import (
	"company-share/internal/dto"
	"company-share/internal/models"

	"gorm.io/gorm"
)

// CommandQuery 用于在指令仓库内表达检索条件，与 HTTP 层解耦。
type CommandQuery struct {
	Keyword    string
	Category   string
	TagID      string
	CreatedBy  string
	SortBy     string // hot | time
	Page       int
	PageSize   int
	// PublicOnly 为 true 时只返回公开指令，保证公开列表与看板统计使用同一可见范围。
	PublicOnly bool
}

// CommandRepository 负责指令表及其关联的查询与写入。
type CommandRepository struct{ db *gorm.DB }

func NewCommandRepository(db *gorm.DB) *CommandRepository { return &CommandRepository{db: db} }

func (r *CommandRepository) Create(c *models.Command) error { return r.db.Create(c).Error }

// FindByID 返回指令及其关联（分类、作者、标签、占位符）。
func (r *CommandRepository) FindByID(id string) (*models.Command, error) {
	var c models.Command
	err := r.db.
		Preload("Category").
		Preload("Author").
		Preload("Tags").
		Preload("Placeholders").
		First(&c, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Search 按条件检索并分页返回。sortMode=hot 按 use_count，否则按时间。
func (r *CommandRepository) Search(q CommandQuery) ([]models.Command, int64, error) {
	tx := r.db.Model(&models.Command{}).
		Preload("Category").
		Preload("Author").
		Preload("Tags").
		Preload("Placeholders")

	if q.Keyword != "" {
		like := "%" + q.Keyword + "%"
		tx = tx.Where("title LIKE ? OR content LIKE ? OR description LIKE ?", like, like, like)
	}
	if q.Category != "" {
		tx = tx.Where("category_id = ?", q.Category)
	}
	if q.CreatedBy != "" {
		tx = tx.Where("created_by = ?", q.CreatedBy)
	}
	if q.TagID != "" {
		tx = tx.Joins("JOIN command_tags ON command_tags.command_id = commands.id").
			Where("command_tags.tag_id = ?", q.TagID)
	}
	if q.PublicOnly {
		tx = tx.Where("is_public = ?", true)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if q.SortBy == "hot" {
		tx = tx.Order("use_count desc, created_at desc")
	} else {
		tx = tx.Order("created_at desc")
	}

	if q.PageSize > 0 {
		offset := (q.Page - 1) * q.PageSize
		tx = tx.Offset(offset).Limit(q.PageSize)
	}

	var list []models.Command
	if err := tx.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *CommandRepository) Update(c *models.Command) error {
	return r.db.Save(c).Error
}

func (r *CommandRepository) Delete(id string) error {
	return r.db.Delete(&models.Command{}, "id = ?", id).Error
}

// IncrementUseCount 原子地让某指令使用次数 +1。
func (r *CommandRepository) IncrementUseCount(id string) error {
	return r.db.Model(&models.Command{}).
		Where("id = ?", id).
		UpdateColumn("use_count", gorm.Expr("use_count + 1")).Error
}

// TopByUseCount 返回使用次数最高的 N 条指令。
// onlyPublic 为 true 时只统计公开指令，保证公开列表与看板统计使用同一可见范围。
func (r *CommandRepository) TopByUseCount(limit int, onlyPublic bool) ([]models.Command, error) {
	var list []models.Command
	tx := r.db.Order("use_count desc, created_at desc").Limit(limit)
	if onlyPublic {
		tx = tx.Where("is_public = ?", true)
	}
	err := tx.Find(&list).Error
	return list, err
}

// Count 返回指令总数。
func (r *CommandRepository) Count() (int64, error) {
	var c int64
	err := r.db.Model(&models.Command{}).Count(&c).Error
	return c, err
}

// CountPublic 返回公开指令总数，用于数据看板。
func (r *CommandRepository) CountPublic() (int64, error) {
	var c int64
	err := r.db.Model(&models.Command{}).Where("is_public = ?", true).Count(&c).Error
	return c, err
}

// FindFavorites 返回某用户收藏的指令列表。
func (r *CommandRepository) FindFavorites(userID string, page, pageSize int) ([]models.Command, int64, error) {
	tx := r.db.Model(&models.Command{}).
		Preload("Category").
		Preload("Author").
		Preload("Tags").
		Joins("JOIN favorites ON favorites.command_id = commands.id").
		Where("favorites.user_id = ?", userID)

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if pageSize > 0 {
		tx = tx.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	var list []models.Command
	if err := tx.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// TopCategories 返回指令数最多的 N 个分类（含分类信息与计数）。
// 仅统计公开指令，保证公开列表与看板统计使用同一可见范围。
func (r *CommandRepository) TopCategories(limit int) ([]dto.TopCategoryDTO, error) {
	var rows []dto.TopCategoryDTO
	err := r.db.Table("commands").
		Select("categories.id as id, categories.name as name, categories.icon as icon, count(*) as count").
		Joins("JOIN categories ON categories.id = commands.category_id").
		Where("commands.is_public = ?", true).
		Group("commands.category_id").
		Order("count desc").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}
