// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package password

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/auth/password"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ForgotSendCodeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ForgotSendCodeReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := password.NewForgotSendCodeLogic(r.Context(), svcCtx)
		err := l.ForgotSendCode(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, map[string]any{})
		}
	}
}
