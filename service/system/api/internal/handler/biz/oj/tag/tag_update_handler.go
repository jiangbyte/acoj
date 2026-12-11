// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/tag"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func TagUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OjTagUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := tag.NewTagUpdateLogic(r.Context(), svcCtx)
		err := l.TagUpdate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
