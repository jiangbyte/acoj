package appcfg

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type memLoader struct {
	n    atomic.Int64
	list []Item
}

func (m *memLoader) ListEnabled(ctx context.Context) ([]Item, error) {
	m.n.Add(1)
	out := make([]Item, len(m.list))
	copy(out, m.list)
	return out, nil
}

func TestInvalidateAdvancesGenAcrossReaders(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()

	rdb, err := redis.NewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	if err != nil {
		t.Fatal(err)
	}
	loader := &memLoader{list: []Item{{ConfigKey: "k", ConfigValue: "v1", Status: 1}}}
	svc := New(rdb, loader, time.Minute)

	ctx := context.Background()
	if got := svc.GetString(ctx, "k", ""); got != "v1" {
		t.Fatalf("got %q", got)
	}
	if loader.n.Load() != 1 {
		t.Fatalf("loads=%d", loader.n.Load())
	}
	// 命中缓存
	_ = svc.GetString(ctx, "k", "")
	if loader.n.Load() != 1 {
		t.Fatalf("expected cache hit, loads=%d", loader.n.Load())
	}

	loader.list = []Item{{ConfigKey: "k", ConfigValue: "v2", Status: 1}}
	if err := svc.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	if got := svc.GetString(ctx, "k", ""); got != "v2" {
		t.Fatalf("after invalidate got %q", got)
	}
	if loader.n.Load() != 2 {
		t.Fatalf("expected reload after invalidate, loads=%d", loader.n.Load())
	}
}
