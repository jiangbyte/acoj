// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package public

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/config/public"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ConfigPublicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		l := public.NewConfigPublicLogic(r.Context(), svcCtx)
		resp, err := l.ConfigPublic()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
