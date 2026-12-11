// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package announcement

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/contest/announcement"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ContestAnnouncementCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OjContestAnnouncementCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := announcement.NewContestAnnouncementCreateLogic(r.Context(), svcCtx)
		resp, err := l.ContestAnnouncementCreate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
