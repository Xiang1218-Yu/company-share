package handlers

import (
	"errors"
	"net/http"

	"company-share/internal/dto"
	"company-share/internal/middleware"
	"company-share/internal/services"
	"company-share/internal/utils"

	"github.com/gin-gonic/gin"
)

// CommandHandler 处理指令的增删改查与使用/收藏。
type CommandHandler struct{ svc *services.CommandService }

func NewCommandHandler(svc *services.CommandService) *CommandHandler {
	return &CommandHandler{svc: svc}
}

// Create POST /api/v1/commands
func (h *CommandHandler) Create(c *gin.Context) {
	if !middleware.IsAdmin(c) && middleware.CurrentUserID(c) == "" {
		utils.Fail(c, http.StatusUnauthorized, "未认证")
		return
	}
	var req dto.CommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效: "+err.Error())
		return
	}
	resp, err := h.svc.Create(req, middleware.CurrentUserID(c))
	if err != nil {
		statusForCommandErr(c, err)
		return
	}
	utils.Created(c, resp)
}

// List GET /api/v1/commands —— 走搜索参数（关键词/分类/标签/排序/分页）。
func (h *CommandHandler) List(c *gin.Context) {
	page, pageSize := utils.ParsePaging(c)
	sq := dto.SearchQuery{
		Keyword:  c.Query("q"),
		Category: c.Query("category"),
		Tag:      c.Query("tag"),
		SortBy:   c.DefaultQuery("sort", "time"),
		Page:     page,
		PageSize: pageSize,
	}
	result, err := h.svc.Search(sq)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.OK(c, result)
}

// Get GET /api/v1/commands/:id
func (h *CommandHandler) Get(c *gin.Context) {
	resp, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		statusForCommandErr(c, err)
		return
	}
	utils.OK(c, resp)
}

// Update PUT /api/v1/commands/:id
func (h *CommandHandler) Update(c *gin.Context) {
	var req dto.CommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效")
		return
	}
	resp, err := h.svc.Update(c.Param("id"), req, middleware.CurrentUserID(c), middleware.IsAdmin(c))
	if err != nil {
		statusForCommandErr(c, err)
		return
	}
	utils.OK(c, resp)
}

// Delete DELETE /api/v1/commands/:id
func (h *CommandHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id"), middleware.CurrentUserID(c), middleware.IsAdmin(c)); err != nil {
		statusForCommandErr(c, err)
		return
	}
	utils.OK(c, gin.H{"message": "已删除"})
}

// Use POST /api/v1/commands/:id/use
func (h *CommandHandler) Use(c *gin.Context) {
	var req dto.UseRequest
	_ = c.ShouldBindJSON(&req) // 可空请求体
	resp, err := h.svc.RecordUse(c.Param("id"), middleware.CurrentUserID(c), req)
	if err != nil {
		statusForCommandErr(c, err)
		return
	}
	utils.OK(c, resp)
}

// Favorite POST /api/v1/commands/:id/favorite
func (h *CommandHandler) Favorite(c *gin.Context) {
	faved, err := h.svc.ToggleFavorite(middleware.CurrentUserID(c), c.Param("id"))
	if err != nil {
		statusForCommandErr(c, err)
		return
	}
	utils.OK(c, gin.H{"favorited": faved})
}

// Hot GET /api/v1/commands/hot
func (h *CommandHandler) Hot(c *gin.Context) {
	list, err := h.svc.Hot()
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.OK(c, list)
}

// Search GET /api/v1/search
func (h *CommandHandler) Search(c *gin.Context) {
	h.List(c) // 与 List 等价，保留独立路由以便语义清晰
}

// Favorites GET /api/v1/favorites
func (h *CommandHandler) Favorites(c *gin.Context) {
	page, pageSize := utils.ParsePaging(c)
	result, err := h.svc.ListFavorites(middleware.CurrentUserID(c), page, pageSize)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.OK(c, result)
}

// statusForCommandErr 将业务错误映射到合适的 HTTP 状态码。
func statusForCommandErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrCommandNotFound):
		utils.Fail(c, http.StatusNotFound, err.Error())
	case errors.Is(err, services.ErrNoPermission):
		utils.Fail(c, http.StatusForbidden, err.Error())
	case errors.Is(err, services.ErrCategoryMissing):
		utils.Fail(c, http.StatusBadRequest, err.Error())
	default:
		utils.Fail(c, http.StatusBadRequest, err.Error())
	}
}

// Protected command handlers rely on middleware authentication.