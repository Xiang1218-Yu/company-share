package utils

import (
	"encoding/json"
	"errors"
	"strings"
)

// RenderCommand 将命令模板中的 {{key}} 占位符用 params 替换为实际值。
// 采用简单的字符串替换而非 Go text/template，因为占位符语法 {{key}}
// 是自定义的纯文本标记，与 Go 模板的动作语法冲突。
// 单一职责：模板渲染，不校验参数合法性（由调用方负责）。
func RenderCommand(templateText string, params map[string]string) (string, error) {
	out := templateText
	for key, val := range params {
		out = strings.ReplaceAll(out, "{{"+key+"}}", val)
	}
	// 检查是否仍有未替换的占位符
	if strings.Contains(out, "{{") && strings.Contains(out, "}}") {
		out = strings.ReplaceAll(out, "{{", "")
		out = strings.ReplaceAll(out, "}}", "")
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
