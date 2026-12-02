package profile

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/profile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ProfileMeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := profile.NewProfileMeLogic(r.Context(), svcCtx)
		resp, err := l.ProfileMe()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
