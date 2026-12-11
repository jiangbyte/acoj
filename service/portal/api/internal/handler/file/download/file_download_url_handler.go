// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package download

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/file/download"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func FileDownloadUrlHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.FileDownloadUrlReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := download.NewFileDownloadUrlLogic(r.Context(), svcCtx)
		resp, err := l.FileDownloadUrl(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
