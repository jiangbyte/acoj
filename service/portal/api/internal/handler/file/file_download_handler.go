package file

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/storage"
	filelogic "github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// FileDownloadHandler 鉴权流式下载；仅本人上传且已登记元数据的对象。
func FileDownloadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 登录与规范化 key
		uid, err := idconvert.ParseID(authctx.UserId(r.Context()))
		if err != nil || uid == 0 {
			httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录"))
			return
		}
		raw := strings.TrimSpace(r.URL.Query().Get("key"))
		if raw == "" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 不能为空"))
			return
		}
		key, nErr := storage.NormalizeKey(raw)
		if nErr != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 无效"))
			return
		}

		// 2. 元数据存在且归属本人
		meta, mErr := svcCtx.BizFile.FindByObjectKey(r.Context(), key)
		if mErr != nil {
			if errors.Is(mErr, gorm.ErrRecordNotFound) {
				httpx.ErrorCtx(r.Context(), w, errorx.New(404, "文件不存在"))
				return
			}
			httpx.ErrorCtx(r.Context(), w, mErr)
			return
		}
		if meta.CreatedBy != uid {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "无权下载该文件"))
			return
		}

		// 3. Open 流式写出
		store, sErr := svcCtx.FileStore.Get(r.Context())
		if sErr != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
			return
		}
		rc, info, oErr := store.Open(r.Context(), key)
		if oErr != nil {
			httpx.ErrorCtx(r.Context(), w, filelogic.MapStorageErr(oErr))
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
