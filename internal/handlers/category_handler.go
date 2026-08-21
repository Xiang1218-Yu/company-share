package handlers

import (
	"errors"
	"net/http"

	"company-share/internal/dto"
	"company-share/internal/services"
	"company-share/internal/utils"

	"github.com/gin-gonic/gin"
)

// CategoryHandler 处理分类的增删改查。
type CategoryHandler struct{ svc *services.CategoryService }

func NewCategoryHandler(svc *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

// List GET /api/v1/categories
func (h *CategoryHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.OK(c, list)
}

// Create POST /api/v1/categories  （管理员）
func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效")
		return
	}
	cat, err := h.svc.Create(req)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Created(c, cat)
}

// Update PUT /api/v1/categories/:id  （管理员）
func (h *CategoryHandler) Update(c *gin.Context) {
	var req dto.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效")
		return
	}
	cat, err := h.svc.Update(c.Param("id"), req)
	if err != nil {
		statusForCategoryErr(c, err)
		return
	}
	utils.OK(c, cat)
}

// Delete DELETE /api/v1/categories/:id  （管理员）
func (h *CategoryHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		statusForCategoryErr(c, err)
		return
	}
	utils.OK(c, gin.H{"message": "已删除"})
}

func statusForCategoryErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrCategoryNotFound):
		utils.Fail(c, http.StatusNotFound, err.Error())
	case errors.Is(err, services.ErrCategoryInUse):
		utils.Fail(c, http.StatusConflict, err.Error())
	default:
		utils.Fail(c, http.StatusBadRequest, err.Error())
	}
}
