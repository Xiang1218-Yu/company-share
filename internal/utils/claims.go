package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// NewClaims 构造带过期时间的 JWT Claims。
func NewClaims(userID, email, role string, expireHours int) *Claims {
	now := time.Now()
	return &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireHours) * time.Hour)),
			Issuer:    "team-command-share",
		},
	}
}
