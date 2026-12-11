package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/response"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// TestOperLogResultReflectsBusinessCode 业务错误统一映射为 HTTP 200，审计不能靠状态码判定，
// 必须依据 response 回填的业务 code：403 记 fail、成功记 success。
func TestOperLogResultReflectsBusinessCode(t *testing.T) {
	response.Setup()
	var got *audit.OperLog
	mw := NewOperLogMiddleware(func(_ context.Context, row *audit.OperLog) { got = row }, nil, nil)

	h := mw.Handle(func(w http.ResponseWriter, r *http.Request) {
		httpx.ErrorCtx(r.Context(), w, errorx.New(403, "无权限"))
	})
	h(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/user/delete", nil))
	if got == nil || got.Result != "fail" || got.Message != "无权限" {
		t.Fatalf("business error should audit fail: %+v", got)
	}

	got = nil
	h2 := mw.Handle(func(w http.ResponseWriter, r *http.Request) {
		httpx.OkJsonCtx(r.Context(), w, map[string]any{})
	})
	h2(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/user/create", nil))
	if got == nil || got.Result != "success" {
		t.Fatalf("success should audit success: %+v", got)
	}
}
