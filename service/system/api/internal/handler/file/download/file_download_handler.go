package download

import (
	"io"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file/download"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

// FileDownloadHandler 签名直链下载（无 Auth）；校验 HMAC 后流式输出。
func FileDownloadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := download.NewFileDownloadLogic(r.Context(), svcCtx)
		rc, info, err := l.FileDownload(r.Method, r.URL.Path, r.URL.Query())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer func() { _ = rc.Close() }()

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "attachment")
		if info.Size > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
		}
		if info.Integrity.MerkleSHA256 != "" {
			w.Header().Set("X-Content-Merkle-SHA256", info.Integrity.MerkleSHA256)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, rc)
	}
}
