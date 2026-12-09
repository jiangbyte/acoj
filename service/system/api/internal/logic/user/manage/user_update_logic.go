package manage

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
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	usermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type UserUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserUpdateLogic {
	return &UserUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserUpdateLogic) UserUpdate(req *types.UserUpdateReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserUpdate); err != nil {
		return err
	}
	if req.Id == "" {
		return errorx.New(400, "缺少 id")
	}
	id, _ := idconvert.ParseID(req.Id)
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if id == 0 {
		return errorx.New(400, "缺少 id")
	}
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "用户不存在")
	}
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return err
	}
	if err := datascope.AllowUser(scope, uid, idconvert.FormatID(user.Id), idconvert.FormatID(user.OrgId)); err != nil {
		return err
	}
	if err := privceil.AssertCanMutateUser(l.ctx, l.svcCtx, uid, user.Id, true); err != nil {
		return err
	}
	sess, _ := authctx.SessionFrom(l.ctx)
	revalidate := func(fresh *usermodel.SysUser) error {
		if err := datascope.AllowUser(scope, uid, idconvert.FormatID(fresh.Id), idconvert.FormatID(fresh.OrgId)); err != nil {
			return err
		}
		if req.OrgId != "" {
			if err := datascope.AllowOrg(scope, sess.OrgId, req.OrgId); err != nil {
				return err
			}
		}
		return nil
	}

	kickSessions := false
	passwordChanged := false
	orgChanged := false
	var newOrgID uint64
	var oldHash, newHash string
	fields := map[string]any{"updated_by": op}

	if req.OrgId != "" {
		reqOrgId, _ := idconvert.ParseID(req.OrgId)
		if reqOrgId == 0 {
			return errorx.New(400, "组织不存在")
		}
		if _, err := l.svcCtx.Repo.Org.FindById(l.ctx, reqOrgId); err != nil {
			return errorx.New(400, "组织不存在")
		}
		if err := datascope.AllowOrg(scope, sess.OrgId, req.OrgId); err != nil {
			return err
		}
		if reqOrgId != user.OrgId {
			orgChanged = true
			newOrgID = reqOrgId
		}
		fields["org_id"] = reqOrgId
	}
	if req.Nickname != "" {
		fields["nickname"] = req.Nickname
	}
	if req.Password != "" {
		if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
			return err
		}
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
		hashes, err := l.svcCtx.Repo.User.ListRecentPasswordHashes(l.ctx, user.Id, histN)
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
		kickSessions = true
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
			kickSessions = true
		}
		fields["status"] = v
	}

	// 2. 落库（改密时带历史）
	if passwordChanged {
		histN := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordHistoryCount, appcfg.DefaultPasswordHistoryCount)
		if histN <= 0 {
			histN = appcfg.DefaultPasswordHistoryCount
		}
		if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
			fresh, err := tx.User.FindByIdForUpdate(l.ctx, user.Id)
			if err != nil {
				return err
			}
			if err := revalidate(fresh); err != nil {
				return err
			}
			if err := tx.User.AddPasswordHistory(l.ctx, &usermodel.PasswordHistory{
				UserId: user.Id, PasswordHash: oldHash,
			}); err != nil {
				return err
			}
			if err := tx.User.UpdatePasswordIfCurrent(l.ctx, user.Id, op, oldHash, newHash, time.Now(), 1); err != nil {
				return err
			}
			delete(fields, "password_hash")
			delete(fields, "password_changed_at")
			delete(fields, "must_change_password")
			delete(fields, "fail_count")
			delete(fields, "locked_until")
			if err := tx.User.UpdateFields(l.ctx, user.Id, fields); err != nil {
				return err
			}
			return tx.User.TrimPasswordHistory(l.ctx, user.Id, histN)
		}); err != nil {
			if errors.Is(err, usermodel.ErrPasswordConflict) {
				return errorx.New(409, "密码已被并发修改，请刷新后重试")
			}
			return err
		}
	} else {
		if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
			fresh, err := tx.User.FindByIdForUpdate(l.ctx, user.Id)
			if err != nil {
				return err
			}
			if err := revalidate(fresh); err != nil {
				return err
			}
			return tx.User.UpdateFields(l.ctx, user.Id, fields)
		}); err != nil {
			return err
		}
	}

	// 3. 事务外踢会话；组织变更刷新数据范围缓存
	if kickSessions {
		if !passwordChanged {
			_ = l.svcCtx.Repo.User.BumpAuthVersion(l.ctx, user.Id)
		}
		_ = l.svcCtx.SessionStore.DeleteAllByUser(l.ctx, idconvert.FormatID(user.Id))
	}
	if orgChanged {
		uidStr := idconvert.FormatID(user.Id)
		if err := l.svcCtx.RbacGuard.InvalidateUser(l.ctx, uidStr); err != nil {
			return err
		}
		l.svcCtx.SessionStore.UpdateOnlineOrgId(l.ctx, uidStr, idconvert.FormatID(newOrgID))
	}
	operlog.SetSummary(l.ctx, "更新用户「"+user.Username+"」")
	return nil
}
