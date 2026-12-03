// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package submission

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/submission"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func PortalSubmissionPageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PortalSubmissionPageReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := submission.NewPortalSubmissionPageLogic(r.Context(), svcCtx)
		resp, err := l.PortalSubmissionPage(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
