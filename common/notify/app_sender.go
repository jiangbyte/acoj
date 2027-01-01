package notify

import (
	"context"
	"fmt"
	"strings"

	"github.com/jiangbyte/acoj/common/appcfg"
	"github.com/zeromicro/go-zero/core/logx"
)

// AppSender 按 sys_config 热读 mail.*；stub 仅记脱敏日志，smtp 走真实通道。
// 每次发送都重新读取，配置保存并推进代际后立即生效，无需重启。
type AppSender struct {
	appCfg *appcfg.Service
}

// NewAppSender 创建热读邮件通道。
func NewAppSender(appCfg *appcfg.Service) *AppSender {
	return &AppSender{appCfg: appCfg}
}

func (s *AppSender) Channel() string { return "email" }

func (s *AppSender) Send(ctx context.Context, msg Message) error {
	to := strings.TrimSpace(msg.To)
	if to == "" {
		return fmt.Errorf("empty recipient")
	}
	mode := appcfg.DefaultMailMode
	if s != nil && s.appCfg != nil {
		mode = strings.TrimSpace(s.appCfg.GetString(ctx, appcfg.KeyMailMode, appcfg.DefaultMailMode))
	}
	if mode == "" {
		mode = appcfg.DefaultMailMode
	}
	masked := MaskEmail(to)
	if strings.EqualFold(mode, "stub") {
		logx.WithContext(ctx).Infof("邮件已投递(stub) to=%s subject=%s", masked, msg.Subject)
		return nil
	}
	if !strings.EqualFold(mode, "smtp") {
		return fmt.Errorf("不支持的邮件通道")
	}
	cfg := s.resolveSMTP(ctx)
	if strings.TrimSpace(cfg.Host) == "" || strings.TrimSpace(cfg.From) == "" {
		return fmt.Errorf("邮件通道未配置")
	}
	if err := NewSMTPSender(cfg).Send(ctx, msg); err != nil {
		logx.WithContext(ctx).Errorf("邮件投递失败 to=%s reason=%v", masked, err)
		return err
	}
	logx.WithContext(ctx).Infof("邮件已投递 to=%s", masked)
	return nil
}

func (s *AppSender) resolveSMTP(ctx context.Context) SMTPConfig {
	cfg := SMTPConfig{
		Port: appcfg.DefaultMailPort,
		SSL:  appcfg.DefaultMailSSL,
	}
	if s == nil || s.appCfg == nil {
		return cfg
	}
	cfg.Host = strings.TrimSpace(s.appCfg.GetString(ctx, appcfg.KeyMailHost, ""))
	cfg.Port = s.appCfg.GetInt(ctx, appcfg.KeyMailPort, appcfg.DefaultMailPort)
	cfg.Username = strings.TrimSpace(s.appCfg.GetString(ctx, appcfg.KeyMailUsername, ""))
	cfg.Password = s.appCfg.GetString(ctx, appcfg.KeyMailPassword, "")
	cfg.From = strings.TrimSpace(s.appCfg.GetString(ctx, appcfg.KeyMailFrom, ""))
	cfg.SSL = s.appCfg.GetBool(ctx, appcfg.KeyMailSSL, appcfg.DefaultMailSSL)
	return cfg
}
