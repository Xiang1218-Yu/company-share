package services

import (
	"errors"
	"strings"

	"company-share/internal/dto"
	"company-share/internal/models"
	"company-share/internal/repositories"
	"company-share/internal/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	ErrCommandNotFound = errors.New("指令不存在")
	ErrCategoryMissing = errors.New("分类不存在")
	ErrNoPermission    = errors.New("没有权限执行此操作")
)

// CommandService 负责指令的发布、编辑、删除、检索与使用记录。
// 它协调 command / tag / placeholder / usage / favorite / audit 多个仓库，
// 但本身只编排业务流程，不直接接触 gorm.DB。
type CommandService struct {
	commands     *repositories.CommandRepository
	categories   *repositories.CategoryRepository
	tags         *repositories.TagRepository
	placeholders *repositories.PlaceholderRepository
	usage        *repositories.UsageRepository
	favorites    *repositories.FavoriteRepository
	audit        *repositories.AuditRepository
	logger       *zap.Logger
}

func NewCommandService(
	commands *repositories.CommandRepository,
	categories *repositories.CategoryRepository,
	tags *repositories.TagRepository,
	placeholders *repositories.PlaceholderRepository,
	usage *repositories.UsageRepository,
	favorites *repositories.FavoriteRepository,
	audit *repositories.AuditRepository,
	logger *zap.Logger,
) *CommandService {
	return &CommandService{
		commands:     commands,
		categories:   categories,
		tags:         tags,
		placeholders: placeholders,
		usage:        usage,
		favorites:    favorites,
		audit:        audit,
		logger:       logger,
	}
}

// Create 创建指令：写入主体、处理标签、写入占位符，并记录审计日志。
func (s *CommandService) Create(req dto.CommandRequest, userID string) (*dto.CommandResponse, error) {
	if _, err := s.categories.FindByID(req.CategoryID); err != nil {
		return nil, ErrCategoryMissing
	}

	cmd := &models.Command{
		Title:       strings.TrimSpace(req.Title),
		Content:     req.Content,
		Description: req.Description,
		CategoryID:  req.CategoryID,
		CreatedBy:   userID,
		IsPublic:    req.IsPublic,
	}
	if err := s.commands.Create(cmd); err != nil {
		return nil, err
	}

	if err := s.applyTags(cmd.ID, req.Tags); err != nil {
		return nil, err
	}
	if err := s.applyPlaceholders(cmd.ID, req.Placeholders); err != nil {
		return nil, err
	}

	s.audit.Log(userID, models.AuditCreate, "command", cmd.ID)
	if utils.IsSensitiveCommand(cmd.Content) {
		s.logger.Warn("发布了疑似含敏感信息的指令",
			zap.String("command_id", cmd.ID), zap.String("user_id", userID))
	}
	return s.GetByID(cmd.ID)
}

// Update 更新指令，仅作者或管理员可执行。
func (s *CommandService) Update(id string, req dto.CommandRequest, userID string, isAdmin bool) (*dto.CommandResponse, error) {
	cmd, err := s.commands.FindByID(id)
	if err != nil {
		return nil, ErrCommandNotFound
	}
	if !isAdmin && cmd.CreatedBy != userID {
		return nil, ErrNoPermission
	}
	if _, err := s.categories.FindByID(req.CategoryID); err != nil {
		return nil, ErrCategoryMissing
	}

	cmd.Title = strings.TrimSpace(req.Title)
	cmd.Content = req.Content
	cmd.Description = req.Description
	cmd.CategoryID = req.CategoryID
	cmd.IsPublic = req.IsPublic
	if err := s.commands.Update(cmd); err != nil {
		return nil, err
	}
	if err := s.applyTags(cmd.ID, req.Tags); err != nil {
		return nil, err
	}
	if err := s.applyPlaceholders(cmd.ID, req.Placeholders); err != nil {
		return nil, err
	}
	s.audit.Log(userID, models.AuditUpdate, "command", cmd.ID)
	return s.GetByID(cmd.ID)
}

// Delete 删除指令及其占位符，仅作者或管理员可执行。
func (s *CommandService) Delete(id, userID string, isAdmin bool) error {
	cmd, err := s.commands.FindByID(id)
	if err != nil {
		return ErrCommandNotFound
	}
	if !isAdmin && cmd.CreatedBy != userID {
		return ErrNoPermission
	}
	if err := s.placeholders.DeleteByCommandID(id); err != nil {
		return err
	}
	if err := s.commands.Delete(id); err != nil {
		return err
	}
	s.audit.Log(userID, models.AuditDelete, "command", id)
	return nil
}

// GetByID 返回指令详情。
func (s *CommandService) GetByID(id string) (*dto.CommandResponse, error) {
	cmd, err := s.commands.FindByID(id)
	if err != nil {
		return nil, ErrCommandNotFound
	}
	resp := dto.ToCommandResponse(cmd)
	return &resp, nil
}

// Search 按关键词/分类/标签检索并分页。
func (s *CommandService) Search(sq dto.SearchQuery) (*utils.PageResult, error) {
	tagID := sq.Tag
	if tagID != "" {
		// 允许前端按标签名称传参，这里转换为 ID
		if t, err := s.tags.FindByName(sq.Tag); err == nil {
			tagID = t.ID
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	list, total, err := s.commands.Search(repositories.CommandQuery{
		Keyword:  sq.Keyword,
		Category: sq.Category,
		TagID:    tagID,
		SortBy:   sq.SortBy,
		Page:     sq.Page,
		PageSize: sq.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]dto.CommandResponse, 0, len(list))
	for i := range list {
		items = append(items, dto.ToCommandResponse(&list[i]))
	}
	return utils.NewPageResult(items, total, sq.Page, sq.PageSize), nil
}

// Hot 返回热门指令 Top10。
func (s *CommandService) Hot() ([]dto.CommandResponse, error) {
	list, err := s.commands.TopByUseCount(10)
	if err != nil {
		return nil, err
	}
	items := make([]dto.CommandResponse, 0, len(list))
	for i := range list {
		items = append(items, dto.ToCommandResponse(&list[i]))
	}
	return items, nil
}

// RecordUse 记录一次使用：渲染参数、写使用记录、指令计数+1。
func (s *CommandService) RecordUse(id, userID string, req dto.UseRequest) (*dto.UsageDTO, error) {
	cmd, err := s.commands.FindByID(id)
	if err != nil {
		return nil, ErrCommandNotFound
	}
	// 仅当存在占位符时校验渲染；渲染结果不返回给前端，仅留痕。
	// 调用方未提供的参数回退到占位符默认值，避免有默认值的场景被
	// 误判为渲染失败；仍存在缺失参数时渲染报错并不记录成功使用。
	if len(cmd.Placeholders) > 0 {
		params := mergeDefaultParams(cmd.Placeholders, req.Params)
		if _, err := utils.RenderCommand(cmd.Content, params); err != nil {
			return nil, errors.New("参数渲染失败: " + err.Error())
		}
	}

	status := models.UsageSuccess
	if req.Status == string(models.UsageFailed) {
		status = models.UsageFailed
	}
	usage := &models.CommandUsage{
		CommandID: id,
		UserID:    userID,
		Status:    status,
	}
	if err := s.usage.Create(usage); err != nil {
		return nil, err
	}
	_ = s.commands.IncrementUseCount(id)

	resp := dto.UsageDTO{
		ID:        usage.ID,
		CommandID: id,
		Command:   cmd.Title,
		Status:    string(status),
		CreatedAt: usage.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	return &resp, nil
}

// mergeDefaultParams 在调用方提供的参数基础上，为未显式传值的占位符
// 回填默认值。显式参数（含空串）优先于默认值，以尊重调用方的真实意图。
func mergeDefaultParams(placeholders []models.Placeholder, params map[string]string) map[string]string {
	out := make(map[string]string, len(placeholders)+len(params))
	for k, v := range params {
		out[k] = v
	}
	for _, p := range placeholders {
		if p.DefaultValue == "" {
			continue
		}
		if _, ok := out[p.Key]; !ok {
			out[p.Key] = p.DefaultValue
		}
	}
	return out
}

// ToggleFavorite 收藏/取消收藏，返回当前是否已收藏。
func (s *CommandService) ToggleFavorite(userID, commandID string) (bool, error) {
	if _, err := s.commands.FindByID(commandID); err != nil {
		return false, ErrCommandNotFound
	}
	return s.favorites.Toggle(userID, commandID)
}

// ListFavorites 返回某用户收藏的指令分页。
func (s *CommandService) ListFavorites(userID string, page, pageSize int) (*utils.PageResult, error) {
	list, total, err := s.commands.FindFavorites(userID, page, pageSize)
	if err != nil {
		return nil, err
	}
	items := make([]dto.CommandResponse, 0, len(list))
	for i := range list {
		items = append(items, dto.ToCommandResponse(&list[i]))
	}
	return utils.NewPageResult(items, total, page, pageSize), nil
}

// applyTags 将请求中的标签名转为实体并替换关联。
func (s *CommandService) applyTags(commandID string, names []string) error {
	tagIDs := make([]string, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		t, err := s.tags.FindOrCreateByName(n)
		if err != nil {
			return err
		}
		tagIDs = append(tagIDs, t.ID)
	}
	return s.tags.ReplaceCommandTags(commandID, tagIDs)
}

// applyPlaceholders 将 DTO 占位符转为实体并替换。
func (s *CommandService) applyPlaceholders(commandID string, dtos []dto.PlaceholderDTO) error {
	items := make([]models.Placeholder, 0, len(dtos))
	for _, p := range dtos {
		ptype := models.PlaceholderString
		switch p.Type {
		case "number":
			ptype = models.PlaceholderNumber
		case "select":
			ptype = models.PlaceholderSelect
		}
		items = append(items, models.Placeholder{
			CommandID:    commandID,
			Key:          p.Key,
			Label:        p.Label,
			Type:         ptype,
			DefaultValue: p.DefaultValue,
			Options:      utils.EncodeOptions(p.Options),
		})
	}
	return s.placeholders.ReplaceByCommandID(commandID, items)
}
