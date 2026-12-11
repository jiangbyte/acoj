package download

import (
	"io"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file/download"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

// FilePublicHandler 稳定公开直链下载（无 TTL），仅 AccessMode=public 且元数据已登记。
func FilePublicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := download.NewFilePublicLogic(r.Context(), svcCtx)
		rc, info, err := l.FilePublic(r.URL.Query().Get("key"))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer func() { _ = rc.Close() }()

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
		if info.Integrity.MerkleSHA256 != "" {
			w.Header().Set("X-Content-Merkle-SHA256", info.Integrity.MerkleSHA256)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, rc)
	}
}
