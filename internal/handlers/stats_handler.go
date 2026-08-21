package handlers

import (
	"net/http"

	"company-share/internal/middleware"
	"company-share/internal/services"
	"company-share/internal/utils"

	"github.com/gin-gonic/gin"
)

// StatsHandler 处理数据看板与个人统计。
type StatsHandler struct{ svc *services.StatsService }

func NewStatsHandler(svc *services.StatsService) *StatsHandler { return &StatsHandler{svc: svc} }

// Dashboard GET /api/v1/stats/dashboard
func (h *StatsHandler) Dashboard(c *gin.Context) {
	d, err := h.svc.Dashboard()
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if d != nil {
		d.VisibleOnly = true
	}
	utils.OK(c, d)
}

// My GET /api/v1/stats/my
func (h *StatsHandler) My(c *gin.Context) {
	m, err := h.svc.My(middleware.CurrentUserID(c))
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.OK(c, m)
}

// Dashboard responses expose the selected visibility scope.