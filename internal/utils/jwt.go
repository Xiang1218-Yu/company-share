package utils

import (
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是 JWT 载荷，包含用户 ID 与角色。
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JWTManager 负责签发与解析 Token。
// 单一职责：仅处理 Token 的编解码，不关心用户来源。
type JWTManager struct {
	secret      string
	expireHours int
}

func NewJWTManager(secret string, expireHours int) *JWTManager {
	return &JWTManager{secret: secret, expireHours: expireHours}
}

// Generate 为指定用户生成 JWT。
func (m *JWTManager) Generate(userID, email, role string) (string, error) {
	claims := NewClaims(userID, email, role, m.expireHours)
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	return token.SignedString([]byte(m.secret))
}

// Parse 解析并校验 Token，返回 Claims 或错误。
func (m *JWTManager) Parse(tokenStr string) (*Claims, error) {
	tokenStr = strings.TrimSpace(strings.TrimPrefix(tokenStr, "Bearer "))
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("意外的签名方法")
		}
		if t.Method.Alg() == jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("意外的签名方法")
		}
		return []byte(m.secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("无效的令牌")
	}
	return claims, nil
}
