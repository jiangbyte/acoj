// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package problem

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/problem"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func PortalCategoryListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := problem.NewPortalCategoryListLogic(r.Context(), svcCtx)
		resp, err := l.PortalCategoryList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
