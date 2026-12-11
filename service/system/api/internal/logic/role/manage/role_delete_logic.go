package manage

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/audit"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/paging"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type RoleDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDeleteLogic {
	return &RoleDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RoleDeleteLogic) RoleDelete(req *types.IdsReq) error {
	// 1. 校验操作权限与二次确认
	opUID := reqctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, opUID, perm.SystemRoleDelete); err != nil {
		return err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqctx.ReauthTicket(l.ctx)); err != nil {
		return err
	}
	ids, err := paging.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	idInts, err := convert.ParseIDs(ids)
	if err != nil {
		return errorx.New(400, "id 格式错误")
	}
	if len(idInts) == 0 {
		return errorx.New(400, "缺少 ids")
	}
	roles, err := l.svcCtx.Repo.Role.ListByIds(l.ctx, idInts)
	if err != nil {
		return err
	}
	if len(roles) != len(idInts) {
		return errorx.New(404, "角色不存在")
	}
	// 保护角色校验：操作者超管身份只查一次
	if err := privceil.AssertCanMutateRoles(l.ctx, l.svcCtx, opUID, roles); err != nil {
		return err
	}
	// 2. 事务前查出受影响用户，供事后刷缓存
	users, err := l.svcCtx.Repo.User.ListUserIdsByRoles(l.ctx, idInts)
	if err != nil {
		return err
	}
	// 3. 短事务：清用户-角色、角色-资源、指定部门后删角色
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.User.DeleteRelationsByRoleIds(l.ctx, idInts); err != nil {
			return err
		}
		if err := tx.Role.DeleteRelationsByRoleIds(l.ctx, idInts); err != nil {
			return err
		}
		if err := tx.Role.DeleteOrgsByRoleIds(l.ctx, idInts); err != nil {
			return err
		}
		return tx.Role.Delete(l.ctx, idInts)
	}); err != nil {
		return err
	}
	// 4. 事务外刷缓存
	if err := l.svcCtx.RbacGuard.InvalidateUsers(l.ctx, convert.FormatIDs(users)); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "删除角色 "+convert.Int64ToString(int64(len(idInts)))+" 个")
	return nil
}
