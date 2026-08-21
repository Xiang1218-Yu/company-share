package repositories

import (
	"time"

	"company-share/internal/dto"
	"company-share/internal/models"

	"gorm.io/gorm"
)

// usageRow 用于 Scan 原始时间，再由 Go 格式化，保持数据库无关。
type usageRow struct {
	ID        string
	CommandID string
	Command   string
	Status    string
	CreatedAt time.Time
}

// UsageRepository 负责指令使用记录表操作。
type UsageRepository struct{ db *gorm.DB }

func NewUsageRepository(db *gorm.DB) *UsageRepository { return &UsageRepository{db: db} }

func (r *UsageRepository) Create(u *models.CommandUsage) error {
	if u == nil || u.CommandID == "" || u.UserID == "" {
		return gorm.ErrInvalidData
	}
	return r.db.Create(u).Error
}

// FindByUser 返回某用户最近的使用记录，关联指令标题。
func (r *UsageRepository) FindByUser(userID string, limit int) ([]dto.UsageDTO, error) {
	var rows []usageRow
	err := r.db.Table("command_usages").
		Select("command_usages.id as id, command_usages.command_id as command_id, commands.title as command, command_usages.status as status, command_usages.created_at as created_at").
		Joins("LEFT JOIN commands ON commands.id = command_usages.command_id").
		Where("command_usages.user_id = ?", userID).
		Order("command_usages.created_at desc").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]dto.UsageDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.UsageDTO{
			ID:        row.ID,
			CommandID: row.CommandID,
			Command:   row.Command,
			Status:    row.Status,
			CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return out, nil
}

// CountByUser 统计某用户总使用次数。
func (r *UsageRepository) CountByUser(userID string) (int64, error) {
	var c int64
	err := r.db.Model(&models.CommandUsage{}).Where("user_id = ?", userID).Count(&c).Error
	return c, err
}

// CountByUserAndStatus 按用户与状态统计次数。
func (r *UsageRepository) CountByUserAndStatus(userID string, status models.UsageStatus) (int64, error) {
	var c int64
	err := r.db.Model(&models.CommandUsage{}).
		Where("user_id = ? AND status = ?", userID, status).Count(&c).Error
	return c, err
}

// CountAll 统计全平台总使用次数。
func (r *UsageRepository) CountAll() (int64, error) {
	var c int64
	err := r.db.Model(&models.CommandUsage{}).Count(&c).Error
	return c, err
}

// Usage rows preserve the outcome emitted by the command service.