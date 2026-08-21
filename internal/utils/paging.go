package utils

import "strconv"

// parseIntWithDefault 将字符串解析为 int，失败或越界时返回 def 并夹紧到 [min, max]。
func parseIntWithDefault(s string, def, min, max int) int {
	if s == "" {
		return clamp(def, min, max)
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return clamp(def, min, max)
	}
	return clamp(v, min, max)
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
