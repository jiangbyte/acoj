package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/appcfg"
	auditkit "github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/common/response"
	"github.com/jiangbyte/acoj/service/portal/api/internal/model/audit"
	"github.com/zeromicro/go-zero/core/logx"
)

// OperLogWriter 异步/同步落库操作审计。
type OperLogWriter func(ctx context.Context, row *audit.OperLog)

type OperLogMiddleware struct {
	write  OperLogWriter
	queue  *auditkit.Store
	appCfg *appcfg.Service
}

func NewOperLogMiddleware(write OperLogWriter, queue *auditkit.Store, appCfg *appcfg.Service) *OperLogMiddleware {
	return &OperLogMiddleware{write: write, queue: queue, appCfg: appCfg}
}

// auditSensitiveRead 开关 audit.read_enabled 为真时，仅记录白名单内的敏感只读操作，避免日志量爆炸。
func (m *OperLogMiddleware) auditSensitiveRead(ctx context.Context, path string) bool {
	if m.appCfg == nil {
		return false
	}
	if !m.appCfg.GetBool(ctx, appcfg.KeyAuditReadEnabled, appcfg.DefaultAuditReadEnabled) {
		return false
	}
	switch {
	case strings.HasSuffix(path, "/session/tokens"),
		strings.HasSuffix(path, "/session/page"),
		strings.HasSuffix(path, "/session/stats"),
		strings.HasSuffix(path, "/file/download/url"):
		return true
	}
	return false
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Handle 记录写操作审计；GET 跳过以控制日志量。
func (m *OperLogMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !auditkit.OperEnabled(r.Context(), m.appCfg) {
			next(w, r)
			return
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			if !m.auditSensitiveRead(r.Context(), r.URL.Path) {
				next(w, r)
				return
			}
		}
		start := time.Now()
		bodyPreview := ""
		if auditkit.ParamsEnabled(r.Context(), m.appCfg) {
			bodyPreview = auditkit.ReadBodyPreviewMax(r, auditkit.ParamMaxLength(r.Context(), m.appCfg))
		}
		ctx := auditkit.WithHolder(r.Context())
		ctx, respResult := response.WithHolder(ctx)
		r = r.WithContext(ctx)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		sess, _ := reqctx.SessionFrom(r.Context())
		module, action := auditkit.SplitModuleAction(r.URL.Path)
		operUserId, _ := convert.ParseID(sess.UserId)
		asyncID := uint64(0)
		if m.queue != nil && auditkit.ShouldAsync(r.URL.Path) {
			id, err := m.queue.Begin(r.Context(), &auditkit.Event{
				UserId: operUserId, Username: sess.Username, Module: module, Action: action,
				Method: r.Method, Path: r.URL.Path, ReqBody: bodyPreview,
				Ip: reqctx.ClientIP(r.Context()), CreatedAt: time.Now(),
			})
			if err != nil {
				logx.Errorf("enqueue oper audit: %v", err)
			} else {
				asyncID = id
			}
		}
		next(rec, r)

		result := "success"
		message := auditkit.GetSummary(r.Context())
		if rec.status >= 400 {
			result = "fail"
		}
		if respResult != nil && respResult.Code != 0 {
			if respResult.Code != http.StatusOK {
				result = "fail"
			}
			if message == "" {
				message = respResult.Message
			}
		}
		if asyncID != 0 {
			finishCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
			defer cancel()
			if err := m.queue.Finish(finishCtx, asyncID, result, message, time.Since(start).Milliseconds()); err != nil {
				logx.Errorf("finish oper audit outbox %d: %v", asyncID, err)
			}
			return
		}
		if m.write != nil {
			auditCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
			defer cancel()
			m.write(auditCtx, &audit.OperLog{
				UserId:    operUserId,
				Username:  sess.Username,
				Module:    module,
				Action:    action,
				Method:    r.Method,
				Path:      r.URL.Path,
				ReqBody:   bodyPreview,
				Ip:        reqctx.ClientIP(r.Context()),
				LatencyMs: time.Since(start).Milliseconds(),
				Result:    result,
				Message:   message,
			})
		}
	}
}
