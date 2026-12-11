// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package registration

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/contest/registration"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ContestRegistrationPageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OjContestRegistrationPageReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := registration.NewContestRegistrationPageLogic(r.Context(), svcCtx)
		resp, err := l.ContestRegistrationPage(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
