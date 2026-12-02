package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/batchutil"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type UserUnbindRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserUnbindRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserUnbindRolesLogic {
	return &UserUnbindRolesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserUnbindRolesLogic) UserUnbindRoles(req *types.UserBindRolesReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserUnbindRoles); err != nil {
		return err
	}
	roleIdStrs, err := batchutil.CapRequestIDs(req.RoleIds)
	if err != nil {
		return err
	}
	roleIds, err := idconvert.ParseIDs(roleIdStrs)
	if err != nil {
		return errorx.New(400, "角色 id 格式错误")
	}
	if req.UserId == "" || len(roleIds) == 0 {
		return errorx.New(400, "用户和角色不能为空")
	}
	userId, _ := idconvert.ParseID(req.UserId)
	if userId == 0 {
		return errorx.New(400, "用户 id 格式错误")
	}
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, userId)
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
	if err := l.svcCtx.Repo.User.UnbindRoles(l.ctx, userId, roleIds); err != nil {
		return err
	}
	l.svcCtx.RbacGuard.InvalidateUser(l.ctx, idconvert.FormatID(userId))
	operlog.SetSummary(l.ctx, "用户解绑角色")
	return nil
}
