package repositories

import (
	"company-share/internal/dto"
	"company-share/internal/models"

	"gorm.io/gorm"
)

// CommandQuery 用于在指令仓库内表达检索条件，与 HTTP 层解耦。
type CommandQuery struct {
	Keyword   string
	Category  string
	TagID     string
	CreatedBy string
	SortBy    string // hot | time
	Page      int
	PageSize  int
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

// Transaction 在单个数据库事务中执行 fn，任一步失败则整体回滚，
// 用于指令删除时把主体删除与各关联表清理绑定为原子操作。
func (r *CommandRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// Delete 物理删除指定指令。
// tx 为空时使用仓库自身的连接，否则在传入事务内执行。
func (r *CommandRepository) Delete(tx *gorm.DB, id string) error {
	if tx == nil {
		tx = r.db
	}
	return tx.Unscoped().Delete(&models.Command{}, "id = ?", id).Error
}

// IncrementUseCount 原子地让某指令使用次数 +1。
func (r *CommandRepository) IncrementUseCount(id string) error {
	return r.db.Model(&models.Command{}).
		Where("id = ?", id).
		UpdateColumn("use_count", gorm.Expr("use_count + 1")).Error
}

// TopByUseCount 返回使用次数最高的 N 条指令。
func (r *CommandRepository) TopByUseCount(limit int) ([]models.Command, error) {
	var list []models.Command
	err := r.db.Order("use_count desc, created_at desc").Limit(limit).Find(&list).Error
	return list, err
}

// Count 返回指令总数。
func (r *CommandRepository) Count() (int64, error) {
	var c int64
	err := r.db.Model(&models.Command{}).Count(&c).Error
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
func (r *CommandRepository) TopCategories(limit int) ([]dto.TopCategoryDTO, error) {
	var rows []dto.TopCategoryDTO
	err := r.db.Table("commands").
		Select("categories.id as id, categories.name as name, categories.icon as icon, count(*) as count").
		Joins("JOIN categories ON categories.id = commands.category_id").
		Group("commands.category_id").
		Order("count desc").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}

// Command deletion is the final step after dependent cleanup.