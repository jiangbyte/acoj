package config

import (
	"strings"

	"github.com/jiangbyte/light-gozero/common/appcfg"
)

// 只读接口脱敏的密钥类配置键。
var secretConfigKeys = map[string]struct{}{
	appcfg.KeyStorageS3AccessKey: {},
	appcfg.KeyStorageS3SecretKey: {},
}

// IsSecretConfigKey 是否密钥类配置（读脱敏、写空=保持）。
func IsSecretConfigKey(key string) bool {
	_, ok := secretConfigKeys[strings.TrimSpace(key)]
	return ok
}

// MaskSecretValue 脱敏展示：空串保持空；短值全掩；长值保留末 4 位。
func MaskSecretValue(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if len(raw) <= 4 {
		return "****"
	}
	return "****" + raw[len(raw)-4:]
}

// needsStorageSecurityReauth 变更存储安全相关键时须二次确认。
func needsStorageSecurityReauth(keys []string) bool {
	for _, key := range keys {
		switch key {
		case appcfg.KeyStorageAccessMode, appcfg.KeyStorageAllowedExtensions, appcfg.KeyStoragePublicBaseURL:
			return true
		}
	}
	return false
}
