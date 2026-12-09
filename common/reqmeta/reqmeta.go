package reqmeta

import (
	"context"
	"net"
	"net/http"
	"net/netip"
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

// ClientIPFromRequest 仅信任配置 CIDR 内的代理，并从右向左解析转发链。
func ClientIPFromRequest(r *http.Request, trustProxy bool, trustedCIDRs []string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !trustProxy || len(trustedCIDRs) == 0 {
		return host
	}
	trusted := make([]netip.Prefix, 0, len(trustedCIDRs))
	for _, raw := range trustedCIDRs {
		if p, err := netip.ParsePrefix(strings.TrimSpace(raw)); err == nil {
			trusted = append(trusted, p)
		}
	}
	isTrusted := func(ip string) bool {
		addr, err := netip.ParseAddr(ip)
		if err != nil {
			return false
		}
		for _, p := range trusted {
			if p.Contains(addr) {
				return true
			}
		}
		return false
	}
	if !isTrusted(host) {
		return host
	}
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xff == "" {
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			return xri
		}
		return host
	}
	parts := strings.Split(xff, ",")
	client := host
	for i := len(parts) - 1; i >= 0; i-- {
		candidate := strings.TrimSpace(parts[i])
		if candidate == "" {
			continue
		}
		if !isTrusted(client) {
			break
		}
		client = candidate
	}
	return client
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
