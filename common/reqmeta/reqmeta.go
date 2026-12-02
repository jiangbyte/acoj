package reqmeta

import "context"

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
