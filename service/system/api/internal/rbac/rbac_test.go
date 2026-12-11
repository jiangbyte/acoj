package rbac

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func TestInvalidatePreventsStaleBackfill(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})

	var version atomic.Int64
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	guard := NewGuard(rdb, func(context.Context, string) ([]string, error) {
		once.Do(func() { close(started) })
		<-release
		if version.Load() == 0 {
			return []string{"old"}, nil
		}
		return []string{"new"}, nil
	})
	ctx := context.Background()
	done := make(chan []string, 1)
	go func() {
		codes, _ := guard.ListPerms(ctx, "1")
		done <- codes
	}()
	<-started
	version.Store(1)
	if err := guard.InvalidateUser(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	close(release)
	<-done
	codes, err := guard.ListPerms(ctx, "1")
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 1 || codes[0] != "new" {
		t.Fatalf("got stale permissions %#v", codes)
	}
}
