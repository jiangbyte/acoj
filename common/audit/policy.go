package audit

import (
	"context"
	"reflect"

	"github.com/jiangbyte/acoj/common/appcfg"
)

// BoolConfig 读取审计开关。
type BoolConfig interface {
	GetBool(ctx context.Context, key string, def bool) bool
	GetInt(ctx context.Context, key string, def int) int
}

// cfgMissing 识别接口 nil 与 typed nil（如 (*appcfg.Service)(nil)），避免默认开启时 panic。
func cfgMissing(cfg BoolConfig) bool {
	if cfg == nil {
		return true
	}
	v := reflect.ValueOf(cfg)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func:
		return v.IsNil()
	default:
		return false
	}
}

// OperEnabled 操作审计总开关；配置缺失时默认开启。
func OperEnabled(ctx context.Context, cfg BoolConfig) bool {
	if cfgMissing(cfg) {
		return true
	}
	return cfg.GetBool(ctx, appcfg.KeyAuditEnabled, appcfg.DefaultAuditEnabled)
}

// LoginEnabled 登录/退出审计开关；配置缺失时默认开启。
func LoginEnabled(ctx context.Context, cfg BoolConfig) bool {
	if cfgMissing(cfg) {
		return true
	}
	return cfg.GetBool(ctx, appcfg.KeyAuditLoginEnabled, appcfg.DefaultAuditLoginEnabled)
}

// ParamsEnabled 是否记录脱敏请求参数；配置缺失时默认开启。
func ParamsEnabled(ctx context.Context, cfg BoolConfig) bool {
	if cfgMissing(cfg) {
		return true
	}
	return cfg.GetBool(ctx, appcfg.KeyAuditParamsEnabled, appcfg.DefaultAuditParamsEnabled)
}

// ParamMaxLength 审计参数最大长度；配置缺失时默认 2000。
func ParamMaxLength(ctx context.Context, cfg BoolConfig) int {
	if cfgMissing(cfg) {
		return appcfg.DefaultAuditParamMaxLength
	}
	n := cfg.GetInt(ctx, appcfg.KeyAuditParamMaxLength, appcfg.DefaultAuditParamMaxLength)
	if n < 0 {
		return appcfg.DefaultAuditParamMaxLength
	}
	return n
}
