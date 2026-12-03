// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/tag"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func PortalTagListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := tag.NewPortalTagListLogic(r.Context(), svcCtx)
		resp, err := l.PortalTagList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
