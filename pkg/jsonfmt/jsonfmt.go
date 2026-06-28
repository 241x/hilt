package jsonfmt

import (
	"bytes"
	"encoding/json"
	"strings"
)

// ExtractJSON 从字符串中提取 JSON 对象
func ExtractJSON(s string) string {
	pos := strings.IndexByte(s, '{')
	if pos == -1 {
		return s
	}
	return s[pos:]
}

// PrettyPrint 美化 JSON 格式
func PrettyPrint(raw string) (string, error) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return "", err
	}
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	s := buf.String()
	if len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	return s, nil
}

// PrettyPrintBytes 美化 JSON 格式并返回字节数组
func PrettyPrintBytes(raw []byte) ([]byte, error) {
	s, err := PrettyPrint(string(raw))
	if err != nil {
		return nil, err
	}
	return []byte(s), nil
}

// Minify 压缩 JSON 格式
func Minify(raw string) (string, error) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return "", err
	}
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	s := buf.String()
	if len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	return s, nil
}

// Validate 验证 JSON 格式
func Validate(raw string) bool {
	var v any
	return json.Unmarshal([]byte(raw), &v) == nil
}

// Compact 压缩 JSON 格式
func Compact(raw string) (string, error) {
	dst := new(bytes.Buffer)
	if err := json.Compact(dst, []byte(raw)); err != nil {
		return "", err
	}
	return dst.String(), nil
}

// Escape 转义 JSON 字符串中的特殊字符 ( " \ / \n \r \t \b \f 等 )
func Escape(s string) string {
	b, _ := json.Marshal(s)
	return string(b[1 : len(b)-1])
}

// Unescape 去除 JSON 字符串中的转义序列
func Unescape(s string) (string, error) {
	var v string
	err := json.Unmarshal([]byte(`"`+s+`"`), &v)
	return v, err
}
