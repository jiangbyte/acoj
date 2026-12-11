package email

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/audit"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BindEmailConfirmLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBindEmailConfirmLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindEmailConfirmLogic {
	return &BindEmailConfirmLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// BindEmailConfirm 确认绑定/更换邮箱。
func (l *BindEmailConfirmLogic) BindEmailConfirm(req *types.BindEmailConfirmReq) error {
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	op, _ := convert.ParseID(reqctx.UserId(l.ctx))
	if uid == 0 {
		return errorx.New(401, "未登录或登录已失效")
	}
	email := otp.NormalizeEmail(req.Email)
	channel := otp.NormalizeChannel(req.Channel)
	if !otp.ValidEmail(email) {
		return errorx.New(400, "邮箱格式不正确")
	}
	if !l.svcCtx.OtpStore.VerifyCapped(l.ctx, otp.SceneBindEmail, channel, email, req.OtpCode, otp.MaxBindVerifyAttempts) {
		return errorx.New(400, "验证码无效或已过期")
	}

	other, err := l.svcCtx.Repo.User.FindByEmail(l.ctx, email)
	if err == nil && other.Id != uid {
		return errorx.New(400, "该邮箱已被占用")
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	if _, err := l.svcCtx.Repo.User.FindById(l.ctx, uid); err != nil {
		return errorx.New(404, "用户不存在")
	}
	if err := l.svcCtx.Repo.User.UpdateEmail(l.ctx, uid, op, &email); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "绑定邮箱")
	return nil
}
