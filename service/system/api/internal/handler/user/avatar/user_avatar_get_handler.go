package avatar

import (
	"io"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/user/avatar"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

// UserAvatarGetHandler 按用户 ID 公开流式输出头像（无需登录）；仅 biz_type=avatar 的安全图片。
func UserAvatarGetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := avatar.NewUserAvatarGetLogic(r.Context(), svcCtx)
		rc, info, contentType, err := l.UserAvatarGet(r.URL.Query().Get("id"))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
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
