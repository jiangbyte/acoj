package middleware

import (
	"net/http"

	"github.com/jiangbyte/acoj/common/reauth"
	"github.com/jiangbyte/acoj/common/reqctx"
)

// ClientMeta 提取客户端 IP / UA / 二次确认票据写入 context（全路由）。
func ClientMeta(trustProxy bool, trustedCIDRs []string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ip := reqctx.ClientIPFromRequest(r, trustProxy, trustedCIDRs)
			ua := r.Header.Get("User-Agent")
			if len(ua) > 255 {
				ua = ua[:255]
			}
			ctx := reqctx.WithClient(r.Context(), ip, ua)
			if t := reauth.TicketFromRequest(r); t != "" {
				ctx = reqctx.WithReauthTicket(ctx, t)
			}
			next(w, r.WithContext(ctx))
		}
	}
}
