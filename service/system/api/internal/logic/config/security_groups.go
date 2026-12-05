package config

// SecurityConfigGroups 网络安全配置专用分组（登录/密码/验证码/OTP/审计开关等）。
var SecurityConfigGroups = []string{"auth", "captcha", "otp", "audit", "ratelimit"}

// ManagedConfigGroups 已有硬编码 KEY 管理页的分组，通用「系统配置」列表不再展示。
var ManagedConfigGroups = append([]string{"storage"}, SecurityConfigGroups...)

func IsSecurityConfigGroup(group string) bool {
	for _, g := range SecurityConfigGroups {
		if g == group {
			return true
		}
	}
	return false
}
