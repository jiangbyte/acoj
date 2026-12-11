package otp

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func testRedis(t *testing.T) *redis.Redis {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	return redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
}

func TestVerifyWrongCodeDoesNotBurn(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, nil)
	ctx := context.Background()
	code, _, ok, err := s.Issue(ctx, SceneLogin, "email", "a@b.com")
	if err != nil || !ok || code == "" {
		t.Fatalf("issue: ok=%v err=%v", ok, err)
	}
	if s.Verify(ctx, SceneLogin, "email", "a@b.com", "000000") {
		t.Fatal("wrong code should fail")
	}
	if !s.Verify(ctx, SceneLogin, "email", "a@b.com", code) {
		t.Fatal("correct code should still work after wrong attempt")
	}
	if s.Verify(ctx, SceneLogin, "email", "a@b.com", code) {
		t.Fatal("code must be single-use")
	}
}

func TestConsumeTokenOnce(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, nil)
	ctx := context.Background()
	tok, _, ok, err := s.IssueToken(ctx, SceneResetPassword, "email", "a@b.com")
	if err != nil || !ok || tok == "" {
		t.Fatalf("issue token: ok=%v err=%v", ok, err)
	}
	target, ok := s.ConsumeToken(ctx, SceneResetPassword, "email", tok)
	if !ok || target != "a@b.com" {
		t.Fatalf("consume: ok=%v target=%q", ok, target)
	}
	if _, ok := s.ConsumeToken(ctx, SceneResetPassword, "email", tok); ok {
		t.Fatal("token must be single-use")
	}
}

func TestConcurrentIssueAllowsOnlyOne(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, func(context.Context) int { return 60 })
	ctx := context.Background()
	start := make(chan struct{})
	var successes atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, ok, err := s.Issue(ctx, SceneLogin, "email", "race@example.com")
			if err == nil && ok {
				successes.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("concurrent issue successes=%d want=1", got)
	}
}

func TestConcurrentTokenIssueLeavesOneValidLink(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, func(context.Context) int { return 60 })
	ctx := context.Background()
	start := make(chan struct{})
	var mu sync.Mutex
	var tokens []string
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			token, _, ok, err := s.IssueToken(ctx, SceneResetPassword, "email", "race@example.com")
			if err == nil && ok {
				mu.Lock()
				tokens = append(tokens, token)
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if len(tokens) != 1 {
		t.Fatalf("issued=%d want=1", len(tokens))
	}
	if target, ok := s.ConsumeToken(ctx, SceneResetPassword, "email", tokens[0]); !ok || target != "race@example.com" {
		t.Fatalf("consume=%q ok=%v", target, ok)
	}
}

func TestVerifyCappedLocksAfterMaxAttempts(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, nil)
	ctx := context.Background()
	code, _, ok, err := s.Issue(ctx, SceneBindEmail, "email", "c@d.com")
	if err != nil || !ok {
		t.Fatalf("issue: ok=%v err=%v", ok, err)
	}
	for i := 0; i < MaxBindVerifyAttempts; i++ {
		if s.VerifyCapped(ctx, SceneBindEmail, "email", "c@d.com", "000000", MaxBindVerifyAttempts) {
			t.Fatalf("wrong code attempt %d should fail", i+1)
		}
	}
	if s.VerifyCapped(ctx, SceneBindEmail, "email", "c@d.com", code, MaxBindVerifyAttempts) {
		t.Fatal("should be locked after max attempts even with correct code")
	}
}

func TestVerifyCappedSuccessWithinLimitClearsCounter(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, nil)
	ctx := context.Background()
	code, _, ok, _ := s.Issue(ctx, SceneBindEmail, "email", "e@f.com")
	if !ok {
		t.Fatal("issue failed")
	}
	for i := 0; i < 2; i++ {
		if s.VerifyCapped(ctx, SceneBindEmail, "email", "e@f.com", "999999", MaxBindVerifyAttempts) {
			t.Fatal("wrong code should fail")
		}
	}
	if !s.VerifyCapped(ctx, SceneBindEmail, "email", "e@f.com", code, MaxBindVerifyAttempts) {
		t.Fatal("correct code should pass within limit")
	}
}
