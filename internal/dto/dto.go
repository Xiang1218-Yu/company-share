package dto

import (
	"company-share/internal/models"
	"company-share/internal/utils"
)

// ==================== 用户认证 DTO ====================

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required,max=100"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string  `json:"token"`
	User  UserDTO `json:"user"`
}

type UpdateProfileRequest struct {
	Name   string `json:"name" binding:"max=100"`
	Avatar string `json:"avatar" binding:"max=255"`
}

// ==================== 用户输出 DTO ====================

type UserDTO struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

func ToUserDTO(u *models.User) UserDTO {
	return UserDTO{
		ID:    u.ID,
		Email: u.Email,
		Name:  u.Name,
		Role:  string(u.Role),
	}
}

// ==================== 分类 DTO ====================

type CategoryRequest struct {
	Name      string `json:"name" binding:"required,max=50"`
	Icon      string `json:"icon" binding:"max=50"`
	SortOrder int    `json:"sort_order"`
}

// ==================== 指令 DTO ====================

type PlaceholderDTO struct {
	Key          string   `json:"key"`
	Label        string   `json:"label"`
	Type         string   `json:"type"`
	DefaultValue string   `json:"default_value"`
	Options      []string `json:"options,omitempty"`
}

type CommandRequest struct {
	Title        string           `json:"title" binding:"required,max=200"`
	Content      string           `json:"content" binding:"required"`
	Description  string           `json:"description"`
	CategoryID   string           `json:"category_id" binding:"required"`
	IsPublic     bool             `json:"is_public"`
	Tags         []string         `json:"tags"`
	Placeholders []PlaceholderDTO `json:"placeholders"`
}

type CommandResponse struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	Content      string           `json:"content"`
	Description  string           `json:"description"`
	CategoryID   string           `json:"category_id"`
	Category     CategoryDTO      `json:"category"`
	CreatedBy    string           `json:"created_by"`
	Author       AuthorDTO        `json:"author"`
	UseCount     int64            `json:"use_count"`
	IsPublic     bool             `json:"is_public"`
	Tags         []TagDTO         `json:"tags"`
	Placeholders []PlaceholderDTO `json:"placeholders"`
	Sensitive    bool             `json:"sensitive"`
	CreatedAt    string           `json:"created_at"`
	UpdatedAt    string           `json:"updated_at"`
}

type CategoryDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
}

type AuthorDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TagDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ToCommandResponse 把模型转换为对外响应，并解码占位符选项。
func ToCommandResponse(cmd *models.Command) CommandResponse {
	resp := CommandResponse{
		ID:          cmd.ID,
		Title:       cmd.Title,
		Content:     cmd.Content,
		Description: cmd.Description,
		CategoryID:  cmd.CategoryID,
		Category: CategoryDTO{
			ID:        cmd.Category.ID,
			Name:      cmd.Category.Name,
			Icon:      cmd.Category.Icon,
			SortOrder: cmd.Category.SortOrder,
		},
		CreatedBy: cmd.CreatedBy,
		Author: AuthorDTO{
			ID:   cmd.Author.ID,
			Name: cmd.Author.Name,
		},
		UseCount:  cmd.UseCount,
		IsPublic:  IsPublicValue(cmd.IsPublic),
		Sensitive: utils.IsSensitiveCommand(cmd.Content),
		CreatedAt: cmd.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: cmd.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
	for _, t := range cmd.Tags {
		resp.Tags = append(resp.Tags, TagDTO{ID: t.ID, Name: t.Name})
	}
	for _, p := range cmd.Placeholders {
		opts, _ := utils.ParseOptions(p.Options)
		resp.Placeholders = append(resp.Placeholders, PlaceholderDTO{
			Key:          p.Key,
			Label:        p.Label,
			Type:         string(p.Type),
			DefaultValue: p.DefaultValue,
			Options:      opts,
		})
	}
	return resp
}

// ==================== 使用记录 DTO ====================

type UseRequest struct {
	Params map[string]string `json:"params"`
	Status string            `json:"status"`
}

type UsageDTO struct {
	ID        string `json:"id"`
	CommandID string `json:"command_id"`
	Command   string `json:"command"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// ==================== 搜索 DTO ====================

type SearchQuery struct {
	Keyword  string
	Category string
	Tag      string
	SortBy   string // hot | time
	Page     int
	PageSize int
}

// ==================== 统计 DTO ====================

type DashboardDTO struct {
	VisibleOnly   bool             `json:"visible_only"`
	TotalCommands int64            `json:"total_commands"`
	TotalUsage    int64            `json:"total_usage"`
	TopCommands   []TopCommandDTO  `json:"top_commands"`
	TopCategories []TopCategoryDTO `json:"top_categories"`
}

type TopCommandDTO struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	UseCount int64  `json:"use_count"`
}

type TopCategoryDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Count int64  `json:"count"`
}

type MyStatsDTO struct {
	TotalUsage   int64      `json:"total_usage"`
	SuccessCount int64      `json:"success_count"`
	FailedCount  int64      `json:"failed_count"`
	RecentUsage  []UsageDTO `json:"recent_usage"`
}

// Dashboard output declares its visibility scope.

// BoolPtr 把请求中的 bool 转为模型使用的 *bool，使显式 false 不被 gorm 当作零值丢弃。
func BoolPtr(b bool) *bool { return &b }

// IsPublicValue 读取 *bool，nil 视为未设置（保守按公开=false 呈现，避免把状态不明的指令当公开）。
// 注：实际存储值由仓库写入，nil 不应出现在已落库的指令上；此函数仅用于输出兜底。
func IsPublicValue(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}
