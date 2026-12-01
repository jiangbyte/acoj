package user

import (
	"context"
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
	bizusermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz_user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BizUserCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizUserCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizUserCreateLogic {
	return &BizUserCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizUserCreateLogic) BizUserCreate(req *types.BizUserCreateReq) (resp *types.IdResp, err error) {
	// 1. 权限与入参
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserCreate); err != nil {
		return nil, err
	}
	if req.Username == "" || req.Password == "" {
		return nil, errorx.New(400, "用户名和密码不能为空")
	}
	if err := passwd.ValidateUsername(req.Username); err != nil {
		return nil, err
	}
	// 2. 解密并校验密码策略（含禁中文）
	plainPwd, err := l.svcCtx.PwdCipher.Decrypt(req.Password)
	if err != nil {
		return nil, errorx.New(400, "密码密文无效")
	}
	minLen := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordMinLen, appcfg.DefaultPasswordMinLen)
	complexityOn := l.svcCtx.AppConfig.GetBool(l.ctx, appcfg.KeyPasswordComplexityEnabled, appcfg.DefaultPasswordComplexityEnabled)
	if err := passwd.ValidateComplexity(plainPwd, minLen, complexityOn); err != nil {
		return nil, err
	}
	status, err := convert.ParseStatus(req.Status, 1)
	if err != nil {
		return nil, err
	}
	hash, err := passwd.Hash(plainPwd)
	if err != nil {
		return nil, err
	}
	// 3. 落库；新建强制下次改密；主键由数据库自增填充
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	now := time.Now()
	u := &bizusermodel.BizUser{
		Username: req.Username, PasswordHash: hash,
		Nickname: req.Nickname, Status: status, PasswordChangedAt: now, MustChangePassword: 1,
		CreatedBy: op, UpdatedBy: op,
	}
	if err := l.svcCtx.Repo.BizUser.Create(l.ctx, u); err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "创建门户用户「"+req.Username+"」")
	return &types.IdResp{Id: idconvert.FormatID(u.Id)}, nil
}
