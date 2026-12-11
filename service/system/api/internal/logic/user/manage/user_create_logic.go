package manage

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/audit"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/password"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	usermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type UserCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCreateLogic {
	return &UserCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserCreateLogic) UserCreate(req *types.UserCreateReq) (resp *types.IdResp, err error) {
	// 1. 校验操作权限与数据范围
	uid := reqctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserCreate); err != nil {
		return nil, err
	}
	if req.Username == "" || req.Password == "" || req.OrgId == "" {
		return nil, errorx.New(400, "组织、用户名和密码不能为空")
	}
	if err := password.ValidateUsername(req.Username); err != nil {
		return nil, err
	}
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	sess, _ := reqctx.SessionFrom(l.ctx)
	if err := datascope.AllowOrg(scope, sess.OrgId, req.OrgId); err != nil {
		return nil, err
	}
	plainPwd, err := l.svcCtx.PwdCipher.Decrypt(req.Password)
	if err != nil {
		return nil, errorx.New(400, "密码密文无效")
	}
	minLen := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordMinLen, appcfg.DefaultPasswordMinLen)
	complexityOn := l.svcCtx.AppConfig.GetBool(l.ctx, appcfg.KeyPasswordComplexityEnabled, appcfg.DefaultPasswordComplexityEnabled)
	if err := password.ValidateComplexity(plainPwd, minLen, complexityOn); err != nil {
		return nil, err
	}
	orgId, _ := convert.ParseID(req.OrgId)
	if orgId == 0 {
		return nil, errorx.New(400, "组织不存在")
	}
	status, err := convert.ParseStatus(req.Status, 1)
	if err != nil {
		return nil, err
	}
	hash, err := password.Hash(plainPwd)
	if err != nil {
		return nil, err
	}
	op, _ := convert.ParseID(reqctx.UserId(l.ctx))
	now := time.Now()
	u := &usermodel.SysUser{
		OrgId: orgId, Username: req.Username, PasswordHash: hash,
		Nickname: req.Nickname, Status: status, PasswordChangedAt: now, MustChangePassword: 1,
		CreatedBy: op, UpdatedBy: op,
	}
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if _, err := tx.Org.FindByIdForShare(l.ctx, orgId); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.New(400, "组织不存在")
			}
			return err
		}
		return tx.User.Create(l.ctx, u)
	}); err != nil {
		return nil, err
	}
	audit.SetSummary(l.ctx, "创建用户「"+req.Username+"」")
	return &types.IdResp{Id: convert.FormatID(u.Id)}, nil
}
