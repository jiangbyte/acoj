package role

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reauth"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/acoj/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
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
	uid := reqctx.UserId(l.ctx)
	// 1. 权限与二次确认（对齐绑角色，防剥离保护账号）
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserUnbindRoles); err != nil {
		return err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqctx.ReauthTicket(l.ctx)); err != nil {
		return err
	}
	roleIdStrs, err := paging.CapRequestIDs(req.RoleIds)
	if err != nil {
		return err
	}
	roleIds, err := convert.ParseIDs(roleIdStrs)
	if err != nil {
		return errorx.New(400, "角色 id 格式错误")
	}
	if req.UserId == "" || len(roleIds) == 0 {
		return errorx.New(400, "用户和角色不能为空")
	}
	userId, _ := convert.ParseID(req.UserId)
	if userId == 0 {
		return errorx.New(400, "用户 id 格式错误")
	}
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, userId)
	if err != nil {
		return errorx.New(404, "用户不存在")
	}
	// 2. 数据范围 + 保护账号
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return err
	}
	if err := datascope.AllowUser(scope, uid, convert.FormatID(user.Id), convert.FormatID(user.OrgId)); err != nil {
		return err
	}
	if err := privceil.AssertCanMutateUser(l.ctx, l.svcCtx, uid, user.Id, true); err != nil {
		return err
	}
	// 3. 解绑并刷缓存
	if err := l.svcCtx.Repo.User.UnbindRoles(l.ctx, userId, roleIds); err != nil {
		return err
	}
	if err := l.svcCtx.RbacGuard.InvalidateUser(l.ctx, convert.FormatID(userId)); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "用户解绑角色")
	return nil
}
