package avatar

import (
	"io"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/profile/avatar"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
)

// ProfileAvatarGetHandler 按用户 ID 公开流式输出门户头像；仅 biz_type=avatar 的安全图片。
func ProfileAvatarGetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := avatar.NewProfileAvatarGetLogic(r.Context(), svcCtx)
		rc, info, contentType, err := l.ProfileAvatarGet(r.URL.Query().Get("id"))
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
