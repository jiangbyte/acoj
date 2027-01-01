package audit

import (
	"context"
	"testing"

	"github.com/jiangbyte/acoj/common/appcfg"
)

type stubCfg struct {
	bools map[string]bool
	ints  map[string]int
}

func (s stubCfg) GetBool(_ context.Context, key string, def bool) bool {
	if v, ok := s.bools[key]; ok {
		return v
	}
	return def
}

func (s stubCfg) GetInt(_ context.Context, key string, def int) int {
	if v, ok := s.ints[key]; ok {
		return v
	}
	return def
}

func TestPolicyDefaultsWhenConfigMissing(t *testing.T) {
	ctx := context.Background()
	var typedNil *appcfg.Service
	for _, cfg := range []BoolConfig{nil, typedNil} {
		if !OperEnabled(ctx, cfg) || !LoginEnabled(ctx, cfg) || !ParamsEnabled(ctx, cfg) {
			t.Fatalf("missing config should default enable: %T", cfg)
		}
		if ParamMaxLength(ctx, cfg) != appcfg.DefaultAuditParamMaxLength {
			t.Fatalf("missing config should default max length")
		}
	}
}

func TestPolicyReadsConfiguredValues(t *testing.T) {
	ctx := context.Background()
	cfg := stubCfg{
		bools: map[string]bool{
			appcfg.KeyAuditEnabled:       false,
			appcfg.KeyAuditLoginEnabled:  false,
			appcfg.KeyAuditParamsEnabled: false,
		},
		ints: map[string]int{appcfg.KeyAuditParamMaxLength: 128},
	}
	if OperEnabled(ctx, cfg) || LoginEnabled(ctx, cfg) || ParamsEnabled(ctx, cfg) {
		t.Fatal("configured false should disable switches")
	}
	if ParamMaxLength(ctx, cfg) != 128 {
		t.Fatalf("max length=%d", ParamMaxLength(ctx, cfg))
	}
	cfg.ints[appcfg.KeyAuditParamMaxLength] = -1
	if ParamMaxLength(ctx, cfg) != appcfg.DefaultAuditParamMaxLength {
		t.Fatal("negative max length should fall back")
	}
}
