package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/jiangbyte/light-gozero/common/auditoutbox"
	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/model/audit"
	"github.com/zeromicro/go-zero/core/logx"
)

// OperLogWriter 异步/同步落库操作审计。
type OperLogWriter func(ctx context.Context, row *audit.OperLog)

type OperLogMiddleware struct {
	write OperLogWriter
	queue *auditoutbox.Store
}

func NewOperLogMiddleware(write OperLogWriter, queue *auditoutbox.Store) *OperLogMiddleware {
	return &OperLogMiddleware{write: write, queue: queue}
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
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		start := time.Now()
		bodyPreview := operlog.ReadBodyPreview(r)
		ctx := operlog.WithHolder(r.Context())
		r = r.WithContext(ctx)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		sess, _ := authctx.SessionFrom(r.Context())
		module, action := operlog.SplitModuleAction(r.URL.Path)
		operUserId, _ := idconvert.ParseID(sess.UserId)
		asyncID := uint64(0)
		if m.queue != nil && auditoutbox.ShouldAsync(r.URL.Path) {
			id, err := m.queue.Begin(r.Context(), &auditoutbox.Event{
				UserId: operUserId, Username: sess.Username, Module: module, Action: action,
				Method: r.Method, Path: r.URL.Path, ReqBody: bodyPreview,
				Ip: reqmeta.ClientIP(r.Context()), CreatedAt: time.Now(),
			})
			if err != nil {
				logx.Errorf("enqueue oper audit: %v", err)
			} else {
				asyncID = id
			}
		}
		next(rec, r)

		result := "success"
		if rec.status >= 400 {
			result = "fail"
		}
		if asyncID != 0 {
			finishCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
			defer cancel()
			if err := m.queue.Finish(finishCtx, asyncID, result, operlog.GetSummary(r.Context()), time.Since(start).Milliseconds()); err != nil {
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
				Ip:        reqmeta.ClientIP(r.Context()),
				LatencyMs: time.Since(start).Milliseconds(),
				Result:    result,
				Message:   operlog.GetSummary(r.Context()),
			})
		}
	}
}
