// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/tag"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func TagOptionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := tag.NewTagOptionsLogic(r.Context(), svcCtx)
		resp, err := l.TagOptions()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
