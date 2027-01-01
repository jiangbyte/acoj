package audit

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
	return ReadBodyPreviewMax(r, 1800)
}

// ReadBodyPreviewMax 与 ReadBodyPreview 相同，并按 maxLen 截断预览；maxLen≤0 时仍回填 body 但不保留预览。
func ReadBodyPreviewMax(r *http.Request, maxLen int) string {
	if r.Body == nil {
		return ""
	}
	// 1. 读完整请求体，再原样回填，避免大 body 被截断后 Parse 失败
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBodyCapture))
	if err != nil {
		return ""
	}
	// body 可能超过 maxBodyCapture：继续读完剩余部分，保证回填的是完整 body（总大小由 MaxBytes 中间件限制）
	if int64(len(raw)) == maxBodyCapture {
		rest, rErr := io.ReadAll(r.Body)
		if rErr != nil {
			return ""
		}
		raw = append(raw, rest...)
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if len(raw) == 0 || maxLen <= 0 {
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
	if utf8.RuneCountInString(s) > maxLen {
		runes := []rune(s)
		s = string(runes[:maxLen])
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

// SplitModuleAction 从 URL 路径拆 module/action。
// 先剥掉 api / vN，再取首段为 module、其余用 / 拼接为 action，避免深层路径被截断。
func SplitModuleAction(path string) (module, action string) {
	// 1. 规范化并去掉空段、api、版本段
	path = strings.Trim(path, "/")
	if path == "" {
		return "", ""
	}
	raw := strings.Split(path, "/")
	parts := make([]string, 0, len(raw))
	for _, p := range raw {
		if p == "" || p == "api" {
			continue
		}
		// 跳过版本段：v1 / v2 / ...
		if len(p) >= 2 && p[0] == 'v' {
			allDigit := true
			for i := 1; i < len(p); i++ {
				if p[i] < '0' || p[i] > '9' {
					allDigit = false
					break
				}
			}
			if allDigit {
				continue
			}
		}
		parts = append(parts, p)
	}
	// 2. 首段 module，其余拼为 action
	switch len(parts) {
	case 0:
		return "", path
	case 1:
		return parts[0], parts[0]
	default:
		return parts[0], strings.Join(parts[1:], "/")
	}
}
