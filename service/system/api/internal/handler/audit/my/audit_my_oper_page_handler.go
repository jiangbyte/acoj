// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package my

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/audit/my"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AuditMyOperPageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AuditOperMyPageReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := my.NewAuditMyOperPageLogic(r.Context(), svcCtx)
		resp, err := l.AuditMyOperPage(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
