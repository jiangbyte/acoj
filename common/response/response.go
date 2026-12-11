package response

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Body 统一 HTTP 包络：code / message / data 三字段常驻；无业务体时 data 为 null。
type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// Result 本次响应的业务码与消息：由 Ok/Error Handler 回填，供操作审计中间件判定成功/失败
// （业务错误统一映射成 HTTP 200，中间件无法靠状态码判定）。
type Result struct {
	Code    int
	Message string
}

type resultHolderKey struct{}

// WithHolder 注入可变的 Result 持有者；handler 写响应时回填，中间件读完即弃。
func WithHolder(ctx context.Context) (context.Context, *Result) {
	res := &Result{}
	return context.WithValue(ctx, resultHolderKey{}, res), res
}

// HolderFrom 取回 Result 持有者；未注入则返回 nil。
func HolderFrom(ctx context.Context) *Result {
	res, _ := ctx.Value(resultHolderKey{}).(*Result)
	return res
}

const (
	codeOK           = 200
	codeInternalFail = -1
	codeNotFound     = 404
	codeNotAllowed   = 405
	msgOK            = "成功"
	msgInternalFail  = "系统内部错误"
	msgNotFound      = "接口不存在"
	msgNotAllowed    = "请求方法不允许"
)

// Setup 注册 go-zero 官方 Ok/Error Handler，使 OkJsonCtx/ErrorCtx 自动包络。
func Setup() {
	// 1. 成功响应：把业务体包进 code/message/data，并回填 Result 供审计
	httpx.SetOkHandler(func(ctx context.Context, v any) any {
		if res := HolderFrom(ctx); res != nil {
			res.Code, res.Message = codeOK, msgOK
		}
		return Body{
			Code:    codeOK,
			Message: msgOK,
			Data:    v,
		}
	})

	// 2. 失败响应：优先映射业务 CodeError；入参解析错误转 400；其余记日志后返回通用失败体
	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		var ce *errorx.CodeError
		if errors.As(err, &ce) && ce != nil {
			if res := HolderFrom(ctx); res != nil {
				res.Code, res.Message = ce.Code, ce.Message
			}
			return http.StatusOK, Body{
				Code:    ce.Code,
				Message: ce.Message,
				Data:    nil,
			}
		}
		// go-zero httpx.Parse 必填缺失等：对外明确 400，不暴露框架英文原文
		if isRequestParseError(err) {
			logc.Infof(ctx, "bad request: %v", err)
			if res := HolderFrom(ctx); res != nil {
				res.Code, res.Message = http.StatusBadRequest, "请求参数无效"
			}
			return http.StatusOK, Body{
				Code:    http.StatusBadRequest,
				Message: "请求参数无效",
				Data:    nil,
			}
		}
		logc.Errorf(ctx, "unhandled error: %v", err)
		if res := HolderFrom(ctx); res != nil {
			res.Code, res.Message = codeInternalFail, msgInternalFail
		}
		return http.StatusOK, Body{
			Code:    codeInternalFail,
			Message: msgInternalFail,
			Data:    nil,
		}
	})
}

// isRequestParseError 识别 go-zero / httpx 入参绑定失败。
func isRequestParseError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "is not set") ||
		strings.Contains(msg, "wrong type for field") ||
		strings.Contains(msg, "field too long") ||
		strings.HasPrefix(msg, "field ") ||
		// JSON 语法错误（非法字符/截断/类型不符），避免落到 -1 内部错误
		strings.Contains(msg, "invalid character") ||
		strings.Contains(msg, "unexpected end of JSON input") ||
		strings.Contains(msg, "unexpected EOF") ||
		strings.Contains(msg, "cannot unmarshal") ||
		strings.Contains(msg, "syntax error")
}

// RestOptions 路由级 404/405 也走统一 JSON 包络，供 MustNewServer 使用。
func RestOptions() []rest.RunOption {
	return []rest.RunOption{
		rest.WithNotFoundHandler(NotFoundHandler()),
		rest.WithNotAllowedHandler(NotAllowedHandler()),
	}
}

// NotFoundHandler 未匹配路由时返回统一包络，避免裸文本 "404 page not found"。
func NotFoundHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. 写出与业务错误一致的 code/message JSON
		httpx.WriteJsonCtx(r.Context(), w, http.StatusNotFound, Body{
			Code:    codeNotFound,
			Message: msgNotFound,
			Data:    nil,
		})
	})
}

// NotAllowedHandler 方法不允许时返回统一包络。
func NotAllowedHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJsonCtx(r.Context(), w, http.StatusMethodNotAllowed, Body{
			Code:    codeNotAllowed,
			Message: msgNotAllowed,
			Data:    nil,
		})
	})
}
