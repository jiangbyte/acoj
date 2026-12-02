package user

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// UserAvatarGetHandler 按用户 ID 公开流式输出头像（无需登录）。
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
		objectKey := strings.TrimSpace(user.Avatar)
		if !strings.HasPrefix(objectKey, "sys/") {
			httpx.ErrorCtx(r.Context(), w, errorx.New(404, "头像不存在"))
			return
		}

		// 2. 取 content_type（元数据优先）并 Open 流式写出
		contentType := "image/jpeg"
		if meta, mErr := svcCtx.Repo.SysFile.FindByObjectKey(r.Context(), objectKey); mErr == nil && meta.ContentType != "" {
			contentType = meta.ContentType
		}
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
