package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jiangbyte/light-gozero/common/response"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func TestAuthRejectsStaleAuthVersion(t *testing.T) {
	response.Setup()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	store := session.NewStore(rdb, func(context.Context) time.Duration { return time.Hour }, "test:auth:", session.RealmAdmin)
	token, err := store.Create(context.Background(), session.Info{UserId: "1", AuthVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	mw := NewAuthMiddleware(store, func(context.Context, string) (UserAccess, error) {
		return UserAccess{Status: 1, AuthVersion: 2}, nil
	})
	called := false
	handler := mw.Handle(func(http.ResponseWriter, *http.Request) {
		called = true
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/page", nil)
	req.Header.Set("Authorization", token)
	rec := httptest.NewRecorder()
	handler(rec, req)
	var body response.Body
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if called || body.Code != http.StatusUnauthorized {
		t.Fatalf("called=%v status=%d body=%+v", called, rec.Code, body)
	}
	info, err := store.Peek(context.Background(), token)
	if err != nil || info != nil {
		t.Fatalf("stale token should be deleted: info=%+v err=%v", info, err)
	}
}
