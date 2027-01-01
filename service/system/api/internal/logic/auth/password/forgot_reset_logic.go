package password

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/acoj/common/appcfg"
	auditkit "github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/otp"
	"github.com/jiangbyte/acoj/common/password"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/model"
	"github.com/jiangbyte/acoj/service/system/api/internal/model/audit"
	usermodel "github.com/jiangbyte/acoj/service/system/api/internal/model/user"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type ForgotResetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewForgotResetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ForgotResetLogic {
	return &ForgotResetLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ForgotReset 凭邮件一次性 token 重置密码并吊销全部会话。
func (l *ForgotResetLogic) ForgotReset(req *types.ForgotResetReq) error {
	ip := reqctx.ClientIP(l.ctx)
	ua := reqctx.UserAgent(l.ctx)
	if req.Token == "" || req.NewPassword == "" {
		return errorx.New(400, "重置令牌和新密码不能为空")
	}

	// 1. 解密新密码并做策略校验
	plain, err := l.svcCtx.PwdCipher.Decrypt(req.NewPassword)
	if err != nil {
		return errorx.New(400, "密码密文无效")
	}
	minLen := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordMinLen, appcfg.DefaultPasswordMinLen)
	complexityOn := l.svcCtx.AppConfig.GetBool(l.ctx, appcfg.KeyPasswordComplexityEnabled, appcfg.DefaultPasswordComplexityEnabled)
	if err := password.ValidateComplexity(plain, minLen, complexityOn); err != nil {
		return err
	}

	// 2. 消费一次性 token，得到绑定邮箱（链接本身不暴露邮箱）
	email, ok := l.svcCtx.OtpStore.ConsumeToken(l.ctx, otp.SceneResetPassword, "email", req.Token)
	if !ok {
		return errorx.New(400, "重置链接无效或已过期")
	}

	// 3. 查用户；统一失败文案
	user, err := l.svcCtx.Repo.User.FindByEmail(l.ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(400, "重置链接无效或已过期")
		}
		return err
	}
	if user.Status != 1 {
		return errorx.New(400, "重置链接无效或已过期")
	}

	// 4. 历史密码校验；0 表示不限制
	histN := password.HistoryCount(l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordHistoryCount, appcfg.DefaultPasswordHistoryCount))
	if histN > 0 {
		hashes, err := l.svcCtx.Repo.User.ListRecentPasswordHashes(l.ctx, user.Id, histN)
		if err != nil {
			return err
		}
		check := append([]string{user.PasswordHash}, hashes...)
		if password.InHistory(plain, check) {
			return errorx.New(400, "不能使用最近用过的密码")
		}
	}

	newHash, err := password.Hash(plain)
	if err != nil {
		return err
	}
	oldHash := user.PasswordHash
	now := time.Now()

	// 5. 短事务：历史 + 列级更新密码
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.User.AddPasswordHistory(l.ctx, &usermodel.PasswordHistory{
			UserId: user.Id, PasswordHash: oldHash,
		}); err != nil {
			return err
		}
		if err := tx.User.UpdatePasswordIfCurrent(l.ctx, user.Id, user.Id, oldHash, newHash, now, 0); err != nil {
			if errors.Is(err, usermodel.ErrPasswordConflict) {
				return errorx.New(409, "密码已被并发修改，请重新发起找回")
			}
			return err
		}
		return tx.User.TrimPasswordHistory(l.ctx, user.Id, histN)
	}); err != nil {
		return err
	}

	// 6. 强退全部会话 + 审计
	_ = l.svcCtx.SessionStore.DeleteAllByUser(l.ctx, convert.FormatID(user.Id))
	l.writeLoginLog(user.Id, user.Username, "success", "找回密码重置成功", ip, ua)
	if auditkit.OperEnabled(l.ctx, l.svcCtx.AppConfig) {
		_ = l.svcCtx.Repo.Audit.CreateOperLog(l.ctx, &audit.OperLog{
			UserId: user.Id, Username: user.Username, Module: "auth", Action: "forgot_reset",
			Method: "POST", Path: "/api/v1/auth/password/forgot/reset", Ip: ip,
			Result: "success", Message: "找回密码重置成功",
		})
	}
	return nil
}

func (l *ForgotResetLogic) writeLoginLog(userId uint64, username, result, message, ip, ua string) {
	if !auditkit.LoginEnabled(l.ctx, l.svcCtx.AppConfig) {
		return
	}
	row := &audit.LoginLog{
		UserId: userId, Username: username, Ip: ip, UserAgent: ua,
		Result: result, Message: message,
	}
	_ = l.svcCtx.Repo.Audit.CreateLoginLog(l.ctx, row)
}
