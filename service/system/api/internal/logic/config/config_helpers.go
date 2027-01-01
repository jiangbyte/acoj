package config

import (
	"context"
	"strconv"
	"strings"

	"github.com/jiangbyte/acoj/common/appcfg"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/storage"
	cfgmodel "github.com/jiangbyte/acoj/service/system/api/internal/model/config"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

func ToConfigItem(row *cfgmodel.SysConfig) *types.ConfigItem {
	val := row.ConfigValue
	if IsSecretConfigKey(row.ConfigKey) {
		val = convert.MaskTail(val, 4)
	}
	return &types.ConfigItem{
		Id: convert.FormatID(row.Id), ConfigKey: row.ConfigKey, ConfigValue: val, ValueType: row.ValueType,
		GroupName: row.GroupName, Remark: row.Remark, Status: convert.Int64ToString(row.Status),
		CreatedBy: convert.FormatID(row.CreatedBy), UpdatedBy: convert.FormatID(row.UpdatedBy),
		CreatedAt: convert.TimeToString(row.CreatedAt), UpdatedAt: convert.TimeToString(row.UpdatedAt),
	}
}

func ValidateConfigValue(valueType, value string) error {
	switch valueType {
	case "int":
		if _, err := strconv.Atoi(value); err != nil {
			return errorx.New(400, "配置值须为整数")
		}
	case "bool":
		if value != "true" && value != "false" && value != "1" && value != "0" {
			return errorx.New(400, "配置值须为布尔值")
		}
	case "string", "json", "":
		// 允许空串以外的任意文本；json 仅存文本，不强制解析
	default:
		return errorx.New(400, "不支持的配置值类型")
	}
	return nil
}

func ValidateConfigBounds(key, valueType, value string) error {
	if valueType != "int" {
		return nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return errorx.New(400, "配置值须为整数")
	}
	switch key {
	case appcfg.KeyTokenTTLSeconds:
		if n < 60 || n > 604800 {
			return errorx.New(400, "会话有效期须在 60～604800 秒")
		}
	case appcfg.KeyIdleTimeoutSeconds:
		if n < 0 || n > 86400 {
			return errorx.New(400, "空闲超时须在 0～86400 秒（0 表示关闭）")
		}
	case appcfg.KeyMaxConcurrentSessions:
		if n < 0 || n > 50 {
			return errorx.New(400, "并发会话上限须在 0～50（0 表示不限制）")
		}
	case appcfg.KeyMaxFailAttempts:
		if n < 1 || n > 20 {
			return errorx.New(400, "失败锁定阈值须在 1～20")
		}
	case appcfg.KeyLockMinutes:
		if n < 1 || n > 1440 {
			return errorx.New(400, "锁定时长须在 1～1440 分钟")
		}
	case appcfg.KeyPasswordMinLen:
		if n < 6 || n > 64 {
			return errorx.New(400, "密码最小长度须在 6～64")
		}
	case appcfg.KeyPasswordExpireDays:
		if n < 0 || n > 3650 {
			return errorx.New(400, "密码过期天数须在 0～3650")
		}
	case appcfg.KeyPasswordHistoryCount:
		if n < 0 || n > 24 {
			return errorx.New(400, "历史密码条数须在 0～24")
		}
	case appcfg.KeyCaptchaTTLSeconds:
		if n < 30 || n > 600 {
			return errorx.New(400, "验证码有效期须在 30～600 秒")
		}
	case appcfg.KeyCaptchaLength:
		if n < 4 || n > 8 {
			return errorx.New(400, "验证码位数须在 4～8")
		}
	case appcfg.KeyOtpEmailTTLSeconds:
		if n < 60 || n > 1800 {
			return errorx.New(400, "邮件验证码有效期须在 60～1800 秒")
		}
	case appcfg.KeyOtpEmailLength:
		if n < 4 || n > 8 {
			return errorx.New(400, "邮件验证码位数须在 4～8")
		}
	case appcfg.KeyOtpSendIntervalSeconds:
		if n < 10 || n > 600 {
			return errorx.New(400, "发码间隔须在 10～600 秒")
		}
	case appcfg.KeyRateLimitPeriodSeconds:
		if n < 1 || n > 3600 {
			return errorx.New(400, "限流周期须在 1～3600 秒")
		}
	case appcfg.KeyRateLimitBLoginQuota, appcfg.KeyRateLimitBCaptchaQuota, appcfg.KeyRateLimitBPublicKeyQuota,
		appcfg.KeyRateLimitCLoginQuota, appcfg.KeyRateLimitCCaptchaQuota, appcfg.KeyRateLimitCPublicKeyQuota:
		if n < 1 || n > 10000 {
			return errorx.New(400, "限流配额须在 1～10000")
		}
	case appcfg.KeyStorageChunkSizeBytes:
		if n < 1024 || n > 64<<20 {
			return errorx.New(400, "分片大小须在 1KiB～64MiB")
		}
	case appcfg.KeyStorageMaxObjectBytes:
		if n < 1024 || n > 1<<40 {
			return errorx.New(400, "对象大小上限不合法")
		}
	case appcfg.KeyStorageUploadExpireSeconds:
		if n < 60 || n > 604800 {
			return errorx.New(400, "上传过期须在 60～604800 秒")
		}
	case appcfg.KeyStorageS3PresignExpireSeconds:
		if n < 60 || n > 86400 {
			return errorx.New(400, "预签名过期须在 60～86400 秒")
		}
	case appcfg.KeyMailPort:
		if n < 1 || n > 65535 {
			return errorx.New(400, "邮件端口须在 1～65535")
		}
	case appcfg.KeyAuditParamMaxLength:
		if n < 0 || n > 10000 {
			return errorx.New(400, "审计参数长度须在 0～10000")
		}
	}
	return nil
}

// validateConfigEnums 校验枚举型 string 配置。
func ValidateConfigEnums(key, value string) error {
	switch key {
	case appcfg.KeyStorageProvider:
		if value != "local" && value != "s3" {
			return errorx.New(400, "storage.provider 须为 local 或 s3")
		}
	case appcfg.KeyStorageAccessMode:
		if value != "private" && value != "public" {
			return errorx.New(400, "storage.access_mode 须为 private 或 public")
		}
	case appcfg.KeyStorageAllowedExtensions:
		if err := storage.ValidateAllowedExtensionsConfig(value); err != nil {
			return err
		}
	case appcfg.KeyMailMode:
		if value != "stub" && value != "smtp" {
			return errorx.New(400, "mail.mode 须为 stub 或 smtp")
		}
	}
	return nil
}

func touchesMailConfig(valueByKey map[string]string) bool {
	for _, key := range []string{
		appcfg.KeyMailMode, appcfg.KeyMailHost, appcfg.KeyMailPort, appcfg.KeyMailUsername,
		appcfg.KeyMailPassword, appcfg.KeyMailFrom, appcfg.KeyMailSSL,
	} {
		if _, ok := valueByKey[key]; ok {
			return true
		}
	}
	return false
}

// ValidateMailSMTP smtp 通道须配齐主机与发件人（本次提交优先，缺省读库）。
func ValidateMailSMTP(ctx context.Context, svcCtx *svc.ServiceContext, valueByKey map[string]string) error {
	if !touchesMailConfig(valueByKey) {
		return nil
	}
	mode := svcCtx.AppConfig.GetString(ctx, appcfg.KeyMailMode, appcfg.DefaultMailMode)
	host := svcCtx.AppConfig.GetString(ctx, appcfg.KeyMailHost, "")
	from := svcCtx.AppConfig.GetString(ctx, appcfg.KeyMailFrom, "")
	if v, ok := valueByKey[appcfg.KeyMailMode]; ok {
		mode = v
	}
	if v, ok := valueByKey[appcfg.KeyMailHost]; ok {
		host = v
	}
	if v, ok := valueByKey[appcfg.KeyMailFrom]; ok {
		from = v
	}
	if mode == "smtp" && (strings.TrimSpace(host) == "" || strings.TrimSpace(from) == "") {
		return errorx.New(400, "SMTP 通道须配齐主机与发件人")
	}
	return nil
}

// validateStorageAccessMode public 时须有 https public_base_url（本次提交优先，缺省读库）。
func ValidateStorageAccessMode(ctx context.Context, svcCtx *svc.ServiceContext, valueByKey map[string]string) error {
	mode := svcCtx.AppConfig.GetString(ctx, appcfg.KeyStorageAccessMode, appcfg.DefaultStorageAccessMode)
	base := svcCtx.AppConfig.GetString(ctx, appcfg.KeyStoragePublicBaseURL, "")
	if v, ok := valueByKey[appcfg.KeyStorageAccessMode]; ok {
		mode = v
	}
	if v, ok := valueByKey[appcfg.KeyStoragePublicBaseURL]; ok {
		base = v
	}
	base = strings.TrimSpace(base)
	if mode == "public" && base == "" {
		return errorx.New(400, "AccessMode=public 时须填写 public_base_url")
	}
	if mode == "public" && base != "" {
		allowInsecure := svcCtx.Config.Storage.AllowInsecurePublicURL
		lower := strings.ToLower(base)
		if !strings.HasPrefix(lower, "https://") && !(allowInsecure && strings.HasPrefix(lower, "http://")) {
			return errorx.New(400, "public_base_url 须为 https（本地调试可开 AllowInsecurePublicURL）")
		}
	}
	return nil
}

// validateStorageProviderSecrets local 须 Root；s3 须 AK/SK（本次提交优先，缺省读库）。
func ValidateStorageProviderSecrets(ctx context.Context, svcCtx *svc.ServiceContext, valueByKey map[string]string) error {
	provider := svcCtx.AppConfig.GetString(ctx, appcfg.KeyStorageProvider, appcfg.DefaultStorageProvider)
	root := svcCtx.AppConfig.GetString(ctx, appcfg.KeyStorageLocalRoot, appcfg.DefaultStorageLocalRoot)
	ak := svcCtx.AppConfig.GetString(ctx, appcfg.KeyStorageS3AccessKey, "")
	sk := svcCtx.AppConfig.GetString(ctx, appcfg.KeyStorageS3SecretKey, "")
	if v, ok := valueByKey[appcfg.KeyStorageProvider]; ok {
		provider = v
	}
	if v, ok := valueByKey[appcfg.KeyStorageLocalRoot]; ok {
		root = v
	}
	if v, ok := valueByKey[appcfg.KeyStorageS3AccessKey]; ok && strings.TrimSpace(v) != "" {
		ak = v
	}
	if v, ok := valueByKey[appcfg.KeyStorageS3SecretKey]; ok && strings.TrimSpace(v) != "" {
		sk = v
	}
	if strings.TrimSpace(root) == "" {
		return errorx.New(400, "storage.local.root 不能为空")
	}
	if provider == "s3" {
		if strings.TrimSpace(ak) == "" || strings.TrimSpace(sk) == "" {
			return errorx.New(400, "provider=s3 时须填写 access_key 与 secret_key")
		}
	}
	return nil
}

// ValidateStorageSizeLimits 保证分片大小不超过单对象上限，避免热更新重建存储失败后继续沿用旧限额。
func ValidateStorageSizeLimits(ctx context.Context, svcCtx *svc.ServiceContext, valueByKey map[string]string) error {
	_, chunkTouched := valueByKey[appcfg.KeyStorageChunkSizeBytes]
	_, maxTouched := valueByKey[appcfg.KeyStorageMaxObjectBytes]
	if !chunkTouched && !maxTouched {
		return nil
	}
	chunk := svcCtx.AppConfig.GetInt(ctx, appcfg.KeyStorageChunkSizeBytes, appcfg.DefaultStorageChunkSizeBytes)
	maxObj := svcCtx.AppConfig.GetInt(ctx, appcfg.KeyStorageMaxObjectBytes, int(appcfg.DefaultStorageMaxObjectBytes))
	if v, ok := valueByKey[appcfg.KeyStorageChunkSizeBytes]; ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return errorx.New(400, "配置值须为整数")
		}
		chunk = n
	}
	if v, ok := valueByKey[appcfg.KeyStorageMaxObjectBytes]; ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return errorx.New(400, "配置值须为整数")
		}
		maxObj = n
	}
	if chunk > maxObj {
		return errorx.New(400, "分片大小不能大于单对象上限")
	}
	return nil
}

// validateIdleVsTokenTTL 保证空闲超时不超过绝对会话有效期（本次提交优先，缺省读库）。
func ValidateIdleVsTokenTTL(ctx context.Context, svcCtx *svc.ServiceContext, valueByKey map[string]string) error {
	tokenTTL := svcCtx.AppConfig.GetInt(ctx, appcfg.KeyTokenTTLSeconds, appcfg.DefaultTokenTTLSeconds)
	idle := svcCtx.AppConfig.GetInt(ctx, appcfg.KeyIdleTimeoutSeconds, appcfg.DefaultIdleTimeoutSeconds)
	if v, ok := valueByKey[appcfg.KeyTokenTTLSeconds]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			tokenTTL = n
		}
	}
	if v, ok := valueByKey[appcfg.KeyIdleTimeoutSeconds]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			idle = n
		}
	}
	if idle > 0 && tokenTTL > 0 && idle > tokenTTL {
		return errorx.New(400, "空闲超时不能大于会话有效期")
	}
	return nil
}
