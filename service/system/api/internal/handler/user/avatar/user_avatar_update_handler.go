// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avatar

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/user/avatar"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func UserAvatarUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserAvatarUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := avatar.NewUserAvatarUpdateLogic(r.Context(), svcCtx)
		err := l.UserAvatarUpdate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, map[string]any{})
		}
	}
}
