package middleware

import (
	"net/http"
	"strings"

	"github.com/jiangbyte/light-gozero/common/reqmeta"
)

// ClientMeta 提取客户端 IP / UA 写入 context（全路由）。
func ClientMeta(trustProxy bool) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ip := reqmeta.ClientIPFromRequest(r, trustProxy)
			ua := r.Header.Get("User-Agent")
			if len(ua) > 255 {
				ua = ua[:255]
			}
			ctx := reqmeta.WithClient(r.Context(), ip, ua)
			if t := strings.TrimSpace(r.Header.Get("X-Reauth-Ticket")); t != "" {
				ctx = reqmeta.WithReauthTicket(ctx, t)
			}
			next(w, r.WithContext(ctx))
		}
	}
}
