package utils

import (
	"encoding/json"
	"errors"
	"strings"
)

// RenderCommand 将命令模板中的 {{key}} 占位符用 params 替换为实际值。
// 采用简单的字符串替换而非 Go text/template，因为占位符语法 {{key}}
// 是自定义的纯文本标记，与 Go 模板的动作语法冲突。
// 单一职责：仅做纯文本替换并报告渲染结果是否完整，不校验参数取值合法性
// （number/select 的取值合法性由调用方负责）。当模板中仍残留未替换的
// {{key}} 占位符时，说明缺少必要参数，返回错误而非静默丢弃占位符。
func RenderCommand(templateText string, params map[string]string) (string, error) {
	out := templateText
	for key, val := range params {
		out = strings.ReplaceAll(out, "{{"+key+"}}", val)
	}
	// 仍有未替换的占位符即说明缺少必要参数，视为渲染失败。
	if idx := strings.Index(out, "{{"); idx >= 0 && strings.Contains(out[idx:], "}}") {
		return "", errors.New("存在未替换的占位符，缺少必要参数")
	}
	return out, nil
}

// ParseOptions 把 select 类型占位符的选项 JSON 字符串解析为切片。
func ParseOptions(raw string) ([]string, error) {
	if raw == "" {
		return nil, nil
	}
	var opts []string
	if err := json.Unmarshal([]byte(raw), &opts); err != nil {
		return nil, errors.New("选项格式无效，应为字符串数组")
	}
	return opts, nil
}

// EncodeOptions 将字符串切片序列化为 JSON 字符串以入库。
func EncodeOptions(opts []string) string {
	if len(opts) == 0 {
		return ""
	}
	b, _ := json.Marshal(opts)
	return string(b)
}
