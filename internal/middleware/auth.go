package middleware

import (
	"net/http"
	"strings"

	"company-share/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// contextKey 是上下文存取用户信息的固定键名。
const (
	ContextUserID = "user_id"
	ContextRole   = "role"
	ContextEmail  = "email"
)

// Auth 校验 JWT 并把用户信息注入上下文。
func Auth(jwt *utils.JWTManager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			utils.Fail(c, http.StatusUnauthorized, "未提供认证令牌")
			c.Abort()
			return
		}
		claims, err := jwt.Parse(token)
		if err != nil {
			logger.Debug("令牌解析失败", zap.Error(err))
			utils.Fail(c, http.StatusUnauthorized, "令牌无效或已过期")
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, strings.ToLower(claims.Role))
		c.Set(ContextEmail, claims.Email)
		c.Next()
	}
}

// RequireRole 限制仅指定角色可访问（如管理员）。
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, _ := c.Get(ContextRole)
		if r != role {
			utils.Fail(c, http.StatusForbidden, "需要管理员权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentUserID 从上下文取出当前用户 ID。
func CurrentUserID(c *gin.Context) string {
	if v, ok := c.Get(ContextUserID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// IsAdmin 判断当前用户是否管理员。
func IsAdmin(c *gin.Context) bool {
	v, _ := c.Get(ContextRole)
	return v == "admin"
}

func extractToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth != "" {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	// 兼容查询参数（便于浏览器简单请求）
	if t := c.Query("token"); t != "" {
		return t
	}
	return ""
}
