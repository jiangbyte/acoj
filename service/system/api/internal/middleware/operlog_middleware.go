package middleware

import (
	"net/http"
	"time"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
)

// OperLogWriter 异步/同步落库操作审计。
type OperLogWriter func(row *audit.OperLog)

type OperLogMiddleware struct {
	write OperLogWriter
}

func NewOperLogMiddleware(write OperLogWriter) *OperLogMiddleware {
	return &OperLogMiddleware{write: write}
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
		next(rec, r)

		sess, _ := authctx.SessionFrom(r.Context())
		module, action := operlog.SplitModuleAction(r.URL.Path)
		result := "success"
		if rec.status >= 400 {
			result = "fail"
		}
		if m.write != nil {
			operUserId, _ := idconvert.ParseID(sess.UserId)
			m.write(&audit.OperLog{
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
