package appcfg

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func TestPublicKeysExcludeSecrets(t *testing.T) {
	secrets := []string{
		KeyMailPassword, KeyMailUsername, KeyMailHost, KeyStorageS3AccessKey, KeyStorageS3SecretKey,
		KeyStorageLocalRoot, KeyRateLimitBLoginQuota, KeyAuditEnabled, KeyMaxFailAttempts,
	}
	have := map[string]bool{}
	for _, key := range PublicKeys {
		have[key] = true
	}
	for _, key := range secrets {
		if have[key] {
			t.Fatalf("secret or internal key leaked: %s", key)
		}
	}
	for _, spec := range PublicSpecs {
		if !have[spec.Key] {
			t.Fatalf("missing public key %s", spec.Key)
		}
	}
}

func TestListPublicUsesDefaultsAndSeesInvalidateImmediately(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb, err := redis.NewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	if err != nil {
		t.Fatal(err)
	}
	loader := &memLoader{list: []Item{
		{ConfigKey: KeyCaptchaLength, ConfigValue: "4", ValueType: "int", GroupName: "captcha", Status: 1},
		{ConfigKey: KeyIdleTimeoutSeconds, ConfigValue: "0", ValueType: "int", GroupName: "auth", Status: 1},
	}}
	svc := New(rdb, loader, time.Minute)
	ctx := context.Background()

	items, err := svc.ListPublic(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, item := range items {
		got[item.ConfigKey] = item.ConfigValue
	}
	if len(items) != len(PublicSpecs) {
		t.Fatalf("public items=%d want=%d", len(items), len(PublicSpecs))
	}
	if got[KeyCaptchaLength] != "4" {
		t.Fatalf("captcha length=%s", got[KeyCaptchaLength])
	}
	if got[KeyIdleTimeoutSeconds] != "0" {
		t.Fatalf("idle 0 should stay disabled, got %s", got[KeyIdleTimeoutSeconds])
	}
	if got[KeyOtpSendIntervalSeconds] != "60" {
		t.Fatalf("missing otp interval default=%s", got[KeyOtpSendIntervalSeconds])
	}
	if got[KeyStorageAllowedExtensions] != DefaultStorageAllowedExtensions {
		t.Fatalf("storage extensions default=%s", got[KeyStorageAllowedExtensions])
	}

	loader.list = []Item{
		{ConfigKey: KeyCaptchaLength, ConfigValue: "6", ValueType: "int", GroupName: "captcha", Status: 1},
		{ConfigKey: KeyOtpSendIntervalSeconds, ConfigValue: "90", ValueType: "int", GroupName: "otp", Status: 1},
	}
	if err := svc.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	items, err = svc.ListPublic(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got = map[string]string{}
	for _, item := range items {
		got[item.ConfigKey] = item.ConfigValue
	}
	if got[KeyCaptchaLength] != "6" || got[KeyOtpSendIntervalSeconds] != "90" {
		t.Fatalf("stale public snapshot: captcha=%s interval=%s", got[KeyCaptchaLength], got[KeyOtpSendIntervalSeconds])
	}
}
