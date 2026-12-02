package notify

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
)

// LogSender 无 SMTP 时的开发态回退：仅打日志，便于本地与 E2E。
type LogSender struct{}

func NewLogSender() *LogSender { return &LogSender{} }

func (s *LogSender) Channel() string { return "email" }

func (s *LogSender) Send(ctx context.Context, msg Message) error {
	logx.WithContext(ctx).Infof("mail(log): to=%s subject=%s body=%s", msg.To, msg.Subject, msg.Body)
	return nil
}
