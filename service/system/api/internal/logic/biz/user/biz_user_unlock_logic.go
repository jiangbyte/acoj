package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BizUserUnlockLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizUserUnlockLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizUserUnlockLogic {
	return &BizUserUnlockLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// BizUserUnlock 清除登录失败锁定（失败次数与锁定截止时间）。
func (l *BizUserUnlockLogic) BizUserUnlock(req *types.BizUserUnlockReq) error {
	// 1. 权限与入参（解锁复用 update 权限）
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserUpdate); err != nil {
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
	// 2. 加载并清锁定
	user, err := l.svcCtx.Repo.BizUser.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "门户用户不存在")
	}
	user.FailCount = 0
	user.LockedUntil = nil
	user.UpdatedBy = op
	if err := l.svcCtx.Repo.BizUser.Save(l.ctx, user); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "解锁门户用户「"+user.Username+"」")
	return nil
}
