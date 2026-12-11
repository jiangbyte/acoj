package svc

// Redis key 前缀（C 端/门户，独立于管理端命名空间）。
const (
	captchaKeyPrefix = "portal:captcha:"
	otpKeyPrefix     = "portal:otp:"
	reauthKeyPrefix  = "portal:reauth:"
)
