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

// AuthHandler 处理认证相关的 HTTP 请求。
type AuthHandler struct{ svc *services.AuthService }

func NewAuthHandler(svc *services.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

// Register POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效: "+err.Error())
		return
	}
	req.Email = dto.NormalizeEmail(req.Email)
	resp, err := h.svc.Register(req)
	if err != nil {
		if errors.Is(err, services.ErrEmailExists) {
			utils.Fail(c, http.StatusConflict, err.Error())
			return
		}
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Created(c, resp)
}

// Login POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效")
		return
	}
	resp, err := h.svc.Login(req)
	if err != nil {
		utils.Fail(c, http.StatusUnauthorized, err.Error())
		return
	}
	utils.OK(c, resp)
}

// Me GET /api/v1/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	user, err := h.svc.GetByID(userID)
	if err != nil {
		utils.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	utils.OK(c, user)
}

// UpdateProfile PUT /api/v1/auth/me
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数无效")
		return
	}
	user, err := h.svc.UpdateProfile(userID, req)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.OK(c, user)
}

// Logout POST /api/v1/auth/logout —— JWT 无服务端态，前端清除令牌即可。
func (h *AuthHandler) Logout(c *gin.Context) {
	utils.OK(c, gin.H{"message": "已登出"})
}
