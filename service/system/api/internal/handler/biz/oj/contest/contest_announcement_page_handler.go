// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package contest

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/contest"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ContestAnnouncementPageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ContestAnnouncementPageReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := contest.NewContestAnnouncementPageLogic(r.Context(), svcCtx)
		resp, err := l.ContestAnnouncementPage(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
