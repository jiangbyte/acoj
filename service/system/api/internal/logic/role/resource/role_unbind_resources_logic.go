package resource

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type RoleUnbindResourcesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleUnbindResourcesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleUnbindResourcesLogic {
	return &RoleUnbindResourcesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RoleUnbindResourcesLogic) RoleUnbindResources(req *types.RoleBindResourcesReq) error {
	// 1. 权限、二次确认与保护角色
	opUID := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, opUID, perm.SystemRoleUnbindResources); err != nil {
		return err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
		return err
	}
	resourceIdStrs, err := batchutil.CapRequestIDs(req.ResourceIds)
	if err != nil {
		return err
	}
	resourceIds, err := idconvert.ParseIDs(resourceIdStrs)
	if err != nil {
		return errorx.New(400, "资源 id 格式错误")
	}
	roleId, _ := idconvert.ParseID(req.RoleId)
	if roleId == 0 || len(resourceIds) == 0 {
		return errorx.New(400, "角色和资源不能为空")
	}
	role, err := l.svcCtx.Repo.Role.FindById(l.ctx, roleId)
	if err != nil {
		return errorx.New(404, "角色不存在")
	}
	if err := privceil.AssertCanMutateRole(l.ctx, l.svcCtx, opUID, role, ""); err != nil {
		return err
	}
	// 2. 批量解绑资源
	if err := l.svcCtx.Repo.Role.UnbindResources(l.ctx, roleId, resourceIds); err != nil {
		return err
	}
	// 3. 刷受影响用户缓存
	users, err := l.svcCtx.Repo.User.ListUserIdsByRoles(l.ctx, []uint64{roleId})
	if err != nil {
		return err
	}
	if err := l.svcCtx.RbacGuard.InvalidateUsers(l.ctx, idconvert.FormatIDs(users)); err != nil {
		return err
	}
	return nil
}
