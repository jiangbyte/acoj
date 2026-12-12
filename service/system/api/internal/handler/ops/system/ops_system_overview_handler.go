// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package system

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/ops/system"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func OpsSystemOverviewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := system.NewOpsSystemOverviewLogic(r.Context(), svcCtx)
		resp, err := l.OpsSystemOverview()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
