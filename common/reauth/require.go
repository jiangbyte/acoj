package reauth

import (
	"context"
	"net/http"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
)

const HeaderTicket = "X-Reauth-Ticket"

// TicketFromRequest 从请求头读取二次确认票据。
func TicketFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(HeaderTicket))
}

// Require 消费当前用户的二次确认票据；失败返回业务错误。
func Require(ctx context.Context, store *Store, ticket string) error {
	uid := authctx.UserId(ctx)
	if uid == "" {
		return errorx.New(401, "未登录或登录已失效")
	}
	if store == nil || !store.Consume(ctx, uid, ticket) {
		return errorx.New(403, "请先完成敏感操作二次确认")
	}
	return nil
}
