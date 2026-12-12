// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package similarity

import (
	"net/http"

	"github.com/jiangbyte/acoj/service/system/api/internal/logic/ops/similarity"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func OpsSimilarityMetricHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := similarity.NewOpsSimilarityMetricLogic(r.Context(), svcCtx)
		resp, err := l.OpsSimilarityMetric()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
