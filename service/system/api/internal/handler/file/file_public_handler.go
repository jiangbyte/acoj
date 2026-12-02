package file

import (
	"io"
	"net/http"
	"strconv"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// FilePublicHandler 稳定公开直链下载（无 TTL），仅 AccessMode=public。
func FilePublicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 模式与 key
		store, err := svcCtx.FileStore.Get(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
			return
		}
		if store.AccessMode() != storage.AccessPublic {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "当前非公开访问模式"))
			return
		}
		key := r.URL.Query().Get("key")
		if key == "" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 不能为空"))
			return
		}

		// 2. 流式写出
		rc, info, err := store.Open(r.Context(), key)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, filelogic.MapStorageErr(err))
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
