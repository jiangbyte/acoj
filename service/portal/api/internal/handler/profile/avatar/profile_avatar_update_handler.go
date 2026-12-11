// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avatar

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/profile/avatar"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ProfileAvatarUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ProfileAvatarUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := avatar.NewProfileAvatarUpdateLogic(r.Context(), svcCtx)
		err := l.ProfileAvatarUpdate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, map[string]any{})
		}
	}
}
