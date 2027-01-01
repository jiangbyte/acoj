package appcfg

import (
	"context"
	"strconv"
)

// PublicSpec 是允许下发给前端的配置项及其缺省值。
type PublicSpec struct {
	Key       string
	ValueType string
	GroupName string
	Default   string
}

// PublicSpecs 前端可即时使用的非敏感配置。密钥、限流、审计和存储凭据不在此列。
var PublicSpecs = []PublicSpec{
	{KeyPasswordMinLen, "int", "auth", strconv.Itoa(DefaultPasswordMinLen)},
	{KeyPasswordComplexityEnabled, "bool", "auth", strconv.FormatBool(DefaultPasswordComplexityEnabled)},
	{KeyPasswordExpireDays, "int", "auth", strconv.Itoa(DefaultPasswordExpireDays)},
	{KeyIdleTimeoutSeconds, "int", "auth", strconv.Itoa(DefaultIdleTimeoutSeconds)},
	{KeyCaptchaTTLSeconds, "int", "captcha", strconv.Itoa(DefaultCaptchaTTLSeconds)},
	{KeyCaptchaLength, "int", "captcha", strconv.Itoa(DefaultCaptchaLength)},
	{KeyOtpEmailTTLSeconds, "int", "otp", strconv.Itoa(DefaultOtpEmailTTLSeconds)},
	{KeyOtpEmailLength, "int", "otp", strconv.Itoa(DefaultOtpEmailLength)},
	{KeyOtpSendIntervalSeconds, "int", "otp", strconv.Itoa(DefaultOtpSendIntervalSeconds)},
	{KeyStorageAllowedExtensions, "string", "storage", DefaultStorageAllowedExtensions},
	{KeyStorageChunkSizeBytes, "int", "storage", strconv.Itoa(DefaultStorageChunkSizeBytes)},
	{KeyStorageMaxObjectBytes, "int", "storage", strconv.FormatInt(DefaultStorageMaxObjectBytes, 10)},
	{KeyStorageUploadExpireSeconds, "int", "storage", strconv.Itoa(DefaultStorageUploadExpireSeconds)},
}

func init() {
	PublicKeys = make([]string, 0, len(PublicSpecs))
	for _, spec := range PublicSpecs {
		PublicKeys = append(PublicKeys, spec.Key)
	}
}

// ListPublic 返回完整公开配置快照。缺行、停用或空值回退默认，避免前端继续使用过期本地值。
func (s *Service) ListPublic(ctx context.Context) ([]Item, error) {
	loaded, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(PublicSpecs))
	for _, spec := range PublicSpecs {
		value := spec.Default
		if item, ok := loaded[spec.Key]; ok && item.Status == 1 && item.ConfigValue != "" {
			value = item.ConfigValue
		}
		out = append(out, Item{
			ConfigKey:   spec.Key,
			ConfigValue: value,
			ValueType:   spec.ValueType,
			GroupName:   spec.GroupName,
			Status:      1,
		})
	}
	return out, nil
}
