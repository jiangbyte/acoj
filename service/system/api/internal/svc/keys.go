package svc

// Redis key 前缀（B 端/管理端）。
const (
	captchaKeyPrefix = "admin:captcha:"
	otpKeyPrefix     = "admin:otp:"
	reauthKeyPrefix  = "admin:reauth:"
)
