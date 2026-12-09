package email

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/notify"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type SendEmailCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendEmailCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendEmailCodeLogic {
	return &SendEmailCodeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SendEmailCode 登录场景发邮箱验证码；对外统一成功文案防枚举。
func (l *SendEmailCodeLogic) SendEmailCode(req *types.SendEmailCodeReq) error {
	// 1. 图形验证码
	if !l.svcCtx.CaptchaStore.Verify(l.ctx, req.CaptchaId, req.CaptchaCode) {
		return errorx.New(400, "验证码错误")
	}
	email := otp.NormalizeEmail(req.Email)
	channel := otp.NormalizeChannel(req.Channel)
	if !otp.ValidEmail(email) {
		return errorx.New(400, "邮箱格式不正确")
	}
	if channel != "email" {
		return errorx.New(400, "暂不支持该发送通道")
	}
	const okMsg = "若邮箱已绑定账号，验证码已发送"

	// 2. 查绑定用户；不存在也返回成功
	user, err := l.svcCtx.Repo.User.FindByEmail(l.ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	if user.Status != 1 {
		return nil
	}

	// 3. 发码（含间隔限制）
	code, ttl, ok, err := l.svcCtx.OtpStore.Issue(l.ctx, otp.SceneLogin, channel, email)
	if err != nil {
		return err
	}
	if !ok {
		return errorx.New(429, "发送过于频繁，请稍后再试")
	}
	body := fmt.Sprintf("您的登录验证码为 %s，%d 秒内有效。如非本人操作请忽略。", code, ttl)
	if err := l.svcCtx.Notifier.Send(l.ctx, channel, notify.Message{
		To: email, Subject: "登录验证码", Body: body,
	}); err != nil {
		l.svcCtx.OtpStore.ReleaseIssue(l.ctx, otp.SceneLogin, channel, email, code)
		l.Errorf("send login otp: %v", err)
		return errorx.New(500, "验证码发送失败")
	}
	_ = okMsg
	return nil
}
