package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reauth"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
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
	uid := reqctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserUpdate); err != nil {
		return err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqctx.ReauthTicket(l.ctx)); err != nil {
		return err
	}
	if req.Id == "" {
		return errorx.New(400, "缺少 id")
	}
	id, _ := convert.ParseID(req.Id)
	op, _ := convert.ParseID(reqctx.UserId(l.ctx))
	if id == 0 {
		return errorx.New(400, "缺少 id")
	}
	// 2. 加载并清锁定
	user, err := l.svcCtx.Repo.BizUser.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "门户用户不存在")
	}
	if err := l.svcCtx.Repo.BizUser.UpdateUnlock(l.ctx, user.Id, op); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "解锁门户用户「"+user.Username+"」")
	return nil
}
