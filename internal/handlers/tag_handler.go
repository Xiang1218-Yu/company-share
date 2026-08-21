package handlers

import (
	"net/http"

	"company-share/internal/services"
	"company-share/internal/utils"

	"github.com/gin-gonic/gin"
)

// TagHandler 处理标签列表查询。
type TagHandler struct{ svc *services.TagService }

func NewTagHandler(svc *services.TagService) *TagHandler { return &TagHandler{svc: svc} }

// List GET /api/v1/tags
func (h *TagHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.OK(c, list)
}
