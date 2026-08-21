package utils

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword 使用 bcrypt 生成密码哈希。
func HashPassword(password string) (string, error) {
	if len(password) < 6 {
		return "", errors.New("密码长度至少 6 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("生成密码哈希失败: %w", err)
	}
	return string(hash), nil
}

// CheckPassword 校验明文密码与哈希是否匹配。
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// IsSensitiveCommand 检测命令内容是否包含疑似敏感信息（密码、密钥、token）。
// 用于在前端提示风险，不阻止发布。
func IsSensitiveCommand(content string) bool {
	lower := strings.ToLower(content)
	keywords := []string{"password", "passwd", "pwd", "secret", "token", "api_key", "apikey", "private_key"}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// IsValidEmail 做一个轻量级的邮箱格式校验，避免引入正则复杂度。
func IsValidEmail(email string) bool {
	if !strings.Contains(email, "@") || len(email) < 5 {
		return false
	}
	parts := strings.SplitN(email, "@", 2)
	if parts[0] == "" || !strings.Contains(parts[1], ".") {
		return false
	}
	for _, r := range email {
		if unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// ClampInt 将 v 限制在 [min, max] 区间。
func ClampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
