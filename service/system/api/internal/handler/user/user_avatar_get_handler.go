package user

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/storage"
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// UserAvatarGetHandler 按用户 ID 公开流式输出头像（无需登录）；仅 biz_type=avatar 的安全图片。
func UserAvatarGetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 解析用户并取 avatar object_key
		idStr := strings.TrimSpace(r.URL.Query().Get("id"))
		uid, err := idconvert.ParseID(idStr)
		if err != nil || uid == 0 {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "id 无效"))
			return
		}
		user, err := svcCtx.Repo.User.FindById(r.Context(), uid)
		if err != nil || strings.TrimSpace(user.Avatar) == "" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(404, "头像不存在"))
			return
		}
		objectKey, nErr := storage.NormalizeKey(strings.TrimSpace(user.Avatar))
		if nErr != nil || !strings.HasPrefix(objectKey, "sys/") {
			httpx.ErrorCtx(r.Context(), w, errorx.New(404, "头像不存在"))
			return
		}

		// 2. 元数据必须存在且为 avatar 图片，阻断把任意文件挂到 avatar 字段后公开读出
		meta, mErr := svcCtx.Repo.SysFile.FindByObjectKey(r.Context(), objectKey)
		if mErr != nil {
			if errors.Is(mErr, gorm.ErrRecordNotFound) {
				httpx.ErrorCtx(r.Context(), w, errorx.New(404, "头像不存在"))
				return
			}
			httpx.ErrorCtx(r.Context(), w, mErr)
			return
		}
		if meta.BizType != "avatar" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(404, "头像不存在"))
			return
		}
		contentType, cErr := storage.ResolveAvatarContentType(meta.ContentType, meta.OriginalName)
		if cErr != nil {
			httpx.ErrorCtx(r.Context(), w, cErr)
			return
		}

		// 3. Open 流式写出
		store, err := svcCtx.FileStore.Get(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
			return
		}
		rc, info, err := store.Open(r.Context(), objectKey)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, filelogic.MapStorageErr(err))
			return
		}
		defer func() { _ = rc.Close() }()

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Content-Disposition", "inline")
		if info.Size > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, rc)
	}
}
