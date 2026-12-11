// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package dicttype

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/dict/dicttype"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func DictTypeCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DictTypeCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := dicttype.NewDictTypeCreateLogic(r.Context(), svcCtx)
		resp, err := l.DictTypeCreate(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
