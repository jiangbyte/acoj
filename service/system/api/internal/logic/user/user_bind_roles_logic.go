package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	usermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type UserBindRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserBindRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserBindRolesLogic {
	return &UserBindRolesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserBindRolesLogic) UserBindRoles(req *types.UserBindRolesReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserBindRoles); err != nil {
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
	roles, err := l.svcCtx.Repo.Role.ListByIds(l.ctx, roleIds)
	if err != nil {
		return err
	}
	if len(roles) != len(roleIds) {
		return errorx.New(400, "角色不存在")
	}
	op, _ := idconvert.ParseID(uid)
	rows := make([]usermodel.RelUserRole, 0, len(roleIds))
	for _, roleId := range roleIds {
		rows = append(rows, usermodel.RelUserRole{UserId: userId, RoleId: roleId, CreatedBy: op})
	}
	if err := l.svcCtx.Repo.User.BindRoles(l.ctx, rows); err != nil {
		return err
	}
	l.svcCtx.RbacGuard.InvalidateUser(l.ctx, idconvert.FormatID(userId))
	operlog.SetSummary(l.ctx, "用户绑定角色")
	return nil
}
