package registration

import (
	"context"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestForceUnregisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestForceUnregisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestForceUnregisterLogic {
	return &ContestForceUnregisterLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端强制退赛。
 */
func (l *ContestForceUnregisterLogic) ContestForceUnregister(req *types.OjContestForceUnregisterReq) error {
	// 1. 权限与参数
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestRegistration); err != nil {
		return err
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}
	uid, err := convert.ParseID(req.UserId)
	if err != nil || uid == 0 {
		return errorx.New(400, "用户 ID 无效")
	}

	// 2. 删除报名
	reg, err := l.svcCtx.OjRepo.FindContestRegistration(l.ctx, cid, uid)
	if err != nil {
		return err
	}
	if reg == nil {
		return errorx.New(404, "未报名")
	}
	if err := l.svcCtx.OjRepo.DeleteContestRegistration(l.ctx, cid, uid); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "强制退赛 user="+req.UserId+" contest="+req.ContestId)
	return nil
}
