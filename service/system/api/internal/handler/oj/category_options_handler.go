// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package oj

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/oj"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CategoryOptionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := oj.NewCategoryOptionsLogic(r.Context(), svcCtx)
		resp, err := l.CategoryOptions()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
