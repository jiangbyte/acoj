package notify

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jiangbyte/acoj/common/appcfg"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type memLoader struct {
	list []appcfg.Item
}

func (m *memLoader) ListEnabled(ctx context.Context) ([]appcfg.Item, error) {
	out := make([]appcfg.Item, len(m.list))
	copy(out, m.list)
	return out, nil
}

func item(key, value string) appcfg.Item {
	return appcfg.Item{ConfigKey: key, ConfigValue: value, Status: 1}
}

func TestAppSenderReadsLatestMailConfig(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	loader := &memLoader{list: []appcfg.Item{
		item(appcfg.KeyMailMode, "stub"),
	}}
	appCfg := appcfg.New(rdb, loader, time.Minute)
	sender := NewAppSender(appCfg)
	ctx := context.Background()

	if err := sender.Send(ctx, Message{To: "user@example.com", Subject: "验证码", Body: "123456"}); err != nil {
		t.Fatalf("stub send: %v", err)
	}

	loader.list = []appcfg.Item{
		item(appcfg.KeyMailMode, "smtp"),
		item(appcfg.KeyMailHost, ""),
		item(appcfg.KeyMailFrom, ""),
	}
	if err := appCfg.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(ctx, Message{To: "user@example.com", Subject: "验证码", Body: "123456"}); err == nil {
		t.Fatal("smtp without host/from should fail after latest config is read")
	}

	loader.list = []appcfg.Item{
		item(appcfg.KeyMailMode, "stub"),
	}
	if err := appCfg.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(ctx, Message{To: "user@example.com", Subject: "验证码", Body: "123456"}); err != nil {
		t.Fatalf("stub after revert: %v", err)
	}
}

func TestMaskEmail(t *testing.T) {
	if got := MaskEmail("alice@example.com"); got != "a***@example.com" {
		t.Fatalf("got %q", got)
	}
	if got := MaskEmail("bad"); got != "***" {
		t.Fatalf("got %q", got)
	}
}
