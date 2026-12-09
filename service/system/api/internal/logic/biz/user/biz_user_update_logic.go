package user

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/passwd"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	bizuser "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BizUserUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizUserUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizUserUpdateLogic {
	return &BizUserUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizUserUpdateLogic) BizUserUpdate(req *types.BizUserUpdateReq) error {
	// 1. 权限与加载用户
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserUpdate); err != nil {
		return err
	}
	if req.Id == "" {
		return errorx.New(400, "缺少 id")
	}
	id, _ := idconvert.ParseID(req.Id)
	if id == 0 {
		return errorx.New(400, "缺少 id")
	}
	user, err := l.svcCtx.Repo.BizUser.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "门户用户不存在")
	}
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))

	passwordChanged := false
	disableUser := false
	var oldHash, newHash string
	fields := map[string]any{"updated_by": op}

	if req.Nickname != "" {
		fields["nickname"] = req.Nickname
	}
	// 2. 可选改密：复杂度 + 历史复用校验
	if req.Password != "" {
		plainPwd, err := l.svcCtx.PwdCipher.Decrypt(req.Password)
		if err != nil {
			return errorx.New(400, "密码密文无效")
		}
		minLen := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordMinLen, appcfg.DefaultPasswordMinLen)
		complexityOn := l.svcCtx.AppConfig.GetBool(l.ctx, appcfg.KeyPasswordComplexityEnabled, appcfg.DefaultPasswordComplexityEnabled)
		if err := passwd.ValidateComplexity(plainPwd, minLen, complexityOn); err != nil {
			return err
		}
		histN := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordHistoryCount, appcfg.DefaultPasswordHistoryCount)
		if histN <= 0 {
			histN = appcfg.DefaultPasswordHistoryCount
		}
		hashes, err := l.svcCtx.Repo.BizUser.ListRecentPasswordHashes(l.ctx, user.Id, histN)
		if err != nil {
			return err
		}
		if passwd.InHistory(plainPwd, append([]string{user.PasswordHash}, hashes...)) {
			return errorx.New(400, "不能使用最近用过的密码")
		}
		newHash, err = passwd.Hash(plainPwd)
		if err != nil {
			return err
		}
		oldHash = user.PasswordHash
		passwordChanged = true
	}
	if req.Status != "" {
		v, err := convert.ParseStatus(req.Status, user.Status)
		if err != nil {
			return err
		}
		if v == 1 {
			fields["fail_count"] = 0
			fields["locked_until"] = nil
		}
		if v == 0 {
			disableUser = true
		}
		fields["status"] = v
	}

	// 3. 落库（改密时写历史并裁剪）
	if passwordChanged {
		histN := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordHistoryCount, appcfg.DefaultPasswordHistoryCount)
		if histN <= 0 {
			histN = appcfg.DefaultPasswordHistoryCount
		}
		if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
			if _, err := tx.BizUser.FindByIdForUpdate(l.ctx, user.Id); err != nil {
				return err
			}
			if err := tx.BizUser.AddPasswordHistory(l.ctx, &bizuser.PasswordHistory{
				UserId: user.Id, PasswordHash: oldHash,
			}); err != nil {
				return err
			}
			if err := tx.BizUser.UpdatePasswordIfCurrent(l.ctx, user.Id, op, oldHash, newHash, time.Now(), 1); err != nil {
				return err
			}
			delete(fields, "fail_count")
			delete(fields, "locked_until")
			if err := tx.BizUser.UpdateFields(l.ctx, user.Id, fields); err != nil {
				return err
			}
			return tx.BizUser.TrimPasswordHistory(l.ctx, user.Id, histN)
		}); err != nil {
			if errors.Is(err, bizuser.ErrPasswordConflict) {
				return errorx.New(409, "密码已被并发修改，请刷新后重试")
			}
			return err
		}
	} else {
		if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
			if _, err := tx.BizUser.FindByIdForUpdate(l.ctx, user.Id); err != nil {
				return err
			}
			return tx.BizUser.UpdateFields(l.ctx, user.Id, fields)
		}); err != nil {
			return err
		}
	}
	if disableUser && !passwordChanged {
		_ = l.svcCtx.Repo.BizUser.BumpAuthVersion(l.ctx, user.Id)
	}
	if passwordChanged || disableUser {
		_ = l.svcCtx.PortalStore.DeleteAllByUser(l.ctx, idconvert.FormatID(user.Id))
	}
	operlog.SetSummary(l.ctx, "更新门户用户「"+user.Username+"」")
	return nil
}
