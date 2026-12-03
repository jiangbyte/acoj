package reqmeta

import (
	"context"
	"net"
	"net/http"
	"strings"
)

type ctxKey int

const (
	keyIP ctxKey = iota
	keyUA
	keyReauthTicket
)

// WithClient 写入客户端 IP 与 User-Agent。
func WithClient(ctx context.Context, ip, ua string) context.Context {
	ctx = context.WithValue(ctx, keyIP, ip)
	return context.WithValue(ctx, keyUA, ua)
}

// ClientIPFromRequest 从请求解析客户端 IP；trustProxy 时优先 X-Forwarded-For / X-Real-IP。
func ClientIPFromRequest(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[0])
		}
		if xri := r.Header.Get("X-Real-IP"); xri != "" {
			return strings.TrimSpace(xri)
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// WithReauthTicket 写入敏感操作二次确认票据。
func WithReauthTicket(ctx context.Context, ticket string) context.Context {
	return context.WithValue(ctx, keyReauthTicket, ticket)
}

func ClientIP(ctx context.Context) string {
	v, _ := ctx.Value(keyIP).(string)
	return v
}

func UserAgent(ctx context.Context) string {
	v, _ := ctx.Value(keyUA).(string)
	return v
}

func ReauthTicket(ctx context.Context) string {
	v, _ := ctx.Value(keyReauthTicket).(string)
	return v
}
