package operlog

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	// 与 Rest MaxBytes 对齐，保证后续 handler 能拿到完整 body
	maxBodyCapture = 1 << 20
	previewBytes   = 4096
)

// ReadBodyPreview 读取请求体并生成脱敏审计预览，同时把完整 body 回填给后续 handler。
func ReadBodyPreview(r *http.Request) string {
	if r.Body == nil {
		return ""
	}
	// 1. 读完整请求体（有上限），再原样回填，避免大 body 被截断后 Parse 失败
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBodyCapture))
	if err != nil {
		return ""
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if len(raw) == 0 {
		return ""
	}
	// 2. 审计预览只用前缀，脱敏后截断
	preview := raw
	if len(preview) > previewBytes {
		preview = preview[:previewBytes]
	}
	var m map[string]any
	if json.Unmarshal(preview, &m) == nil {
		for k := range m {
			if SensitiveJSONKey(k) {
				m[k] = "***"
			}
		}
		b, err := json.Marshal(m)
		if err == nil {
			preview = b
		}
	} else if LooksSensitiveRaw(preview) {
		return "***"
	}
	s := string(preview)
	if utf8.RuneCountInString(s) > 1800 {
		runes := []rune(s)
		s = string(runes[:1800])
	}
	return s
}

// SensitiveJSONKey 判断 JSON 字段名是否含敏感语义。
func SensitiveJSONKey(k string) bool {
	lk := strings.ToLower(k)
	keys := []string{"password", "passwd", "token", "secret", "authorization", "private_key", "cipher"}
	for _, s := range keys {
		if strings.Contains(lk, s) {
			return true
		}
	}
	return false
}

// LooksSensitiveRaw 非 JSON 原文是否像含敏感字段。
func LooksSensitiveRaw(raw []byte) bool {
	low := strings.ToLower(string(raw))
	return strings.Contains(low, "password") || strings.Contains(low, "private_key") || strings.Contains(low, "token")
}

// SplitModuleAction 从 URL 路径拆 module/action（期望 /api/v1/{module}/{action}/...）。
func SplitModuleAction(path string) (module, action string) {
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")
	if len(parts) >= 4 {
		return parts[2], parts[3]
	}
	if len(parts) >= 2 {
		return parts[len(parts)-2], parts[len(parts)-1]
	}
	return "", path
}
