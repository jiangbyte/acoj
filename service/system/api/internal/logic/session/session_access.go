package session

import (
	"context"
	"strings"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	sess "github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

// assertSessionTargetAccess 校验是否可查看/强退目标用户会话。
// admin：走 B 端用户 data_scope；biz：须具备门户用户分页权限（全局运维）。
func assertSessionTargetAccess(ctx context.Context, svcCtx *svc.ServiceContext, realm, targetUserId string) error {
	realm = strings.TrimSpace(realm)
	opUID := reqctx.UserId(ctx)
	switch realm {
	case sess.RealmBiz:
		if err := svcCtx.RbacGuard.Require(ctx, opUID, perm.BizUserPage); err != nil {
			return errorx.New(403, "无门户会话管理权限")
		}
		return nil
	case sess.RealmAdmin, "":
		scope, err := svcCtx.RbacGuard.ResolveDataScope(ctx, opUID)
		if err != nil {
			return err
		}
		uid, err := convert.ParseID(targetUserId)
		if err != nil || uid == 0 {
			return errorx.New(400, "user_id 格式错误")
		}
		user, err := svcCtx.Repo.User.FindById(ctx, uid)
		if err != nil {
			return errorx.New(404, "用户不存在")
		}
		return datascope.AllowUser(scope, opUID, convert.FormatID(user.Id), convert.FormatID(user.OrgId))
	default:
		return errorx.New(400, "realm 无效")
	}
}
