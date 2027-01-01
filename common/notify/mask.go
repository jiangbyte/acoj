package notify

import "strings"

// MaskEmail 邮箱脱敏：保留首字符与域名。
func MaskEmail(email string) string {
	raw := strings.TrimSpace(email)
	at := strings.Index(raw, "@")
	if at <= 0 {
		return "***"
	}
	return raw[:1] + "***" + raw[at:]
}
