package login

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/audit/login"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// AuditLoginExportHandler 输出 CSV 文件流（非 JSON 包络）。
func AuditLoginExportHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AuditLoginExportReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := login.NewAuditLoginExportLogic(r.Context(), svcCtx)
		filename, data, err := l.AuditLoginExport(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(filename)))
		_, _ = w.Write(data)
	}
}
