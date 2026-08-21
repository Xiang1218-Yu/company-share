package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== 基础 ====================

// BaseModel 提供 UUID 主键与时间戳，所有实体表共用。
type BaseModel struct {
	ID        string         `gorm:"type:varchar(36);primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate 钩子：在插入前自动生成 UUID。
func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return nil
}

// ==================== 用户 ====================

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type User struct {
	BaseModel
	Email        string `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"type:varchar(255);not null" json:"-"`
	Name         string `gorm:"type:varchar(100)" json:"name"`
	Avatar       string `gorm:"type:varchar(255)" json:"avatar"`
	Role         Role   `gorm:"type:varchar(20);default:member" json:"role"`
}

func (User) TableName() string { return "users" }

// ==================== 分类 ====================

type Category struct {
	BaseModel
	Name      string `gorm:"type:varchar(50);not null" json:"name"`
	Icon      string `gorm:"type:varchar(50)" json:"icon"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
}

func (Category) TableName() string { return "categories" }

// ==================== 指令 ====================

type Command struct {
	BaseModel
	Title       string   `gorm:"type:varchar(200);not null" json:"title"`
	Content     string   `gorm:"type:text;not null" json:"content"`
	Description string   `gorm:"type:text" json:"description"`
	CategoryID  string   `gorm:"type:varchar(36);index;not null" json:"category_id"`
	CreatedBy   string   `gorm:"type:varchar(36);index;not null" json:"created_by"`
	UseCount    int64    `gorm:"default:0" json:"use_count"`
	IsPublic    bool     `gorm:"default:true" json:"is_public"`

	// 关联（仅查询时使用）
	Category     Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Author       User          `gorm:"foreignKey:CreatedBy" json:"author,omitempty"`
	Tags         []Tag         `gorm:"many2many:command_tags;" json:"tags,omitempty"`
	Placeholders []Placeholder `gorm:"foreignKey:CommandID" json:"placeholders,omitempty"`
}

func (Command) TableName() string { return "commands" }

// ==================== 标签 ====================

type Tag struct {
	BaseModel
	Name string `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
}

func (Tag) TableName() string { return "tags" }

// CommandTag 是 commands 与 tags 的多对多关联表。
type CommandTag struct {
	CommandID string `gorm:"type:varchar(36);primaryKey" json:"command_id"`
	TagID     string `gorm:"type:varchar(36);primaryKey" json:"tag_id"`
}

func (CommandTag) TableName() string { return "command_tags" }

// ==================== 使用记录 ====================

type UsageStatus string

const (
	UsageSuccess UsageStatus = "success"
	UsageFailed  UsageStatus = "failed"
)

type CommandUsage struct {
	BaseModel
	CommandID string `gorm:"type:varchar(36);index;not null" json:"command_id"`
	UserID    string `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Status    UsageStatus `gorm:"type:varchar(20);default:success" json:"status"`
}

func (CommandUsage) TableName() string { return "command_usages" }

// ==================== 收藏 ====================

type Favorite struct {
	BaseModel
	CommandID string `gorm:"type:varchar(36);uniqueIndex:idx_fav_user_command;not null" json:"command_id"`
	UserID    string `gorm:"type:varchar(36);uniqueIndex:idx_fav_user_command;not null" json:"user_id"`
}

func (Favorite) TableName() string { return "favorites" }

// ==================== 参数占位符 ====================

type PlaceholderType string

const (
	PlaceholderString PlaceholderType = "string"
	PlaceholderNumber PlaceholderType = "number"
	PlaceholderSelect PlaceholderType = "select"
)

// Placeholder 表示指令中的可变参数，如 kubectl logs {{pod_name}}。
type Placeholder struct {
	BaseModel
	CommandID    string          `gorm:"type:varchar(36);not null" json:"command_id"`
	Key          string          `gorm:"type:varchar(50);not null" json:"key"`
	Label        string          `gorm:"type:varchar(100)" json:"label"`
	Type         PlaceholderType `gorm:"type:varchar(20);default:string" json:"type"`
	DefaultValue string          `gorm:"type:varchar(255)" json:"default_value"`
	Options      string          `gorm:"type:text" json:"-"` // JSON 字符串，由 DTO 层解析
}

func (Placeholder) TableName() string { return "placeholders" }

// ==================== 操作日志 ====================

type AuditAction string

const (
	AuditCreate AuditAction = "create"
	AuditUpdate AuditAction = "update"
	AuditDelete AuditAction = "delete"
)

type AuditLog struct {
	BaseModel
	UserID   string      `gorm:"type:varchar(36);index" json:"user_id"`
	Action   AuditAction `gorm:"type:varchar(20)" json:"action"`
	Resource string      `gorm:"type:varchar(50)" json:"resource"`
	Detail   string      `gorm:"type:text" json:"detail"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// AllModels 返回所有需要自动迁移的模型，便于数据库层统一调用。
func AllModels() []interface{} {
	return []interface{}{
		&User{},
		&Category{},
		&Command{},
		&Tag{},
		&CommandTag{},
		&CommandUsage{},
		&Favorite{},
		&Placeholder{},
		&AuditLog{},
	}
}

// Command deletion must account for dependent placeholder lifecycle.
// 删除指令时需一并清理的关联：placeholders / command_tags / command_usages /
// favorites。CommandService.Delete 在单事务内完成全部清理，保证不残留指向已删除指令的行。
