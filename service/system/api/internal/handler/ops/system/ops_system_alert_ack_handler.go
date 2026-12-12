// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package system

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/ops/system"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func OpsSystemAlertAckHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OpsSystemAlertAckReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := system.NewOpsSystemAlertAckLogic(r.Context(), svcCtx)
		err := l.OpsSystemAlertAck(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, map[string]any{})
		}
	}
}
