package email

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/notify"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BindEmailSendLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBindEmailSendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindEmailSendLogic {
	return &BindEmailSendLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// BindEmailSend 登录用户换绑邮箱发码。
func (l *BindEmailSendLogic) BindEmailSend(req *types.BindEmailSendReq) error {
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return errorx.New(401, "未登录或登录已失效")
	}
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

	// 1. 邮箱是否已被他人占用
	other, err := l.svcCtx.Repo.User.FindByEmail(l.ctx, email)
	if err == nil && other.Id != uid {
		return errorx.New(400, "该邮箱已被占用")
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	code, ttl, ok, err := l.svcCtx.OtpStore.Issue(l.ctx, otp.SceneBindEmail, channel, email)
	if err != nil {
		return err
	}
	if !ok {
		return errorx.New(429, "发送过于频繁，请稍后再试")
	}
	body := fmt.Sprintf("您正在绑定邮箱，验证码为 %s，%d 秒内有效。", code, ttl)
	if err := l.svcCtx.Notifier.Send(l.ctx, channel, notify.Message{
		To: email, Subject: "绑定邮箱验证码", Body: body,
	}); err != nil {
		l.svcCtx.OtpStore.ReleaseIssue(l.ctx, otp.SceneBindEmail, channel, email, code)
		l.Errorf("send bind email otp: %v", err)
		return errorx.New(500, "验证码发送失败")
	}
	return nil
}
