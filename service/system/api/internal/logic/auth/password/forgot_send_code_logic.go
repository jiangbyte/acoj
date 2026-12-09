package password

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/notify"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ForgotSendCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewForgotSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ForgotSendCodeLogic {
	return &ForgotSendCodeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ForgotSendCode 忘记密码发重置链接；对外统一成功，防邮箱枚举。
func (l *ForgotSendCodeLogic) ForgotSendCode(req *types.ForgotSendCodeReq) error {
	// 1. 校验图形验证码与邮箱格式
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

	// 2. 查绑定用户；不存在或停用时静默成功，防枚举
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

	// 3. 签发一次性 token（链接内不含邮箱）
	token, ttl, ok, err := l.svcCtx.OtpStore.IssueToken(l.ctx, otp.SceneResetPassword, channel, email)
	if err != nil {
		return err
	}
	if !ok {
		return errorx.New(429, "发送过于频繁，请稍后再试")
	}

	// 4. 拼前端重置页链接并发送邮件
	base := strings.TrimRight(strings.TrimSpace(l.svcCtx.Config.FrontendBaseURL), "/")
	if base == "" {
		return errorx.New(500, "未配置前端地址，无法发送重置链接")
	}
	link := fmt.Sprintf("%s/forgot-password?token=%s", base, token)
	body := fmt.Sprintf("您正在重置登录密码，请点击以下链接完成重置（%d 秒内有效，仅可使用一次）：\n%s\n如非本人操作请忽略。", ttl, link)
	if err := l.svcCtx.Notifier.Send(l.ctx, channel, notify.Message{
		To: email, Subject: "重置密码链接", Body: body,
	}); err != nil {
		l.svcCtx.OtpStore.ReleaseToken(l.ctx, otp.SceneResetPassword, channel, email, token)
		l.Errorf("send reset link: %v", err)
		return errorx.New(500, "重置链接发送失败")
	}
	return nil
}
