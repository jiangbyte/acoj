package file

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// FilePublicHandler 稳定公开直链下载（无 TTL），仅 AccessMode=public 且元数据已登记。
func FilePublicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 模式与规范化 key
		store, err := svcCtx.FileStore.Get(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
			return
		}
		if store.AccessMode() != storage.AccessPublic {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "当前非公开访问模式"))
			return
		}
		raw := strings.TrimSpace(r.URL.Query().Get("key"))
		if raw == "" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 不能为空"))
			return
		}
		key, err := storage.NormalizeKey(raw)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 无效"))
			return
		}

		// 2. 必须存在文件元数据且行级 access_mode=public，避免全局翻转为 private 对象也公开
		accessOK := false
		if meta, sErr := svcCtx.Repo.SysFile.FindByObjectKey(r.Context(), key); sErr == nil {
			accessOK = strings.EqualFold(meta.AccessMode, string(storage.AccessPublic))
		} else if !errors.Is(sErr, gorm.ErrRecordNotFound) {
			httpx.ErrorCtx(r.Context(), w, sErr)
			return
		} else {
			meta, bErr := svcCtx.Repo.BizFile.FindByObjectKey(r.Context(), key)
			if bErr != nil {
				if errors.Is(bErr, gorm.ErrRecordNotFound) {
					httpx.ErrorCtx(r.Context(), w, errorx.New(404, "文件不存在"))
					return
				}
				httpx.ErrorCtx(r.Context(), w, bErr)
				return
			}
			accessOK = strings.EqualFold(meta.AccessMode, string(storage.AccessPublic))
		}
		if !accessOK {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "文件未公开"))
			return
		}

		// 3. 流式写出（attachment + nosniff）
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
