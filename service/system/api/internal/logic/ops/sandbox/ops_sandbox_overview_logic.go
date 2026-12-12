// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package sandbox

import (
	"context"

	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSandboxOverviewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSandboxOverviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSandboxOverviewLogic {
	return &OpsSandboxOverviewLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSandboxOverview 沙箱集群整体容量与队列概览。
func (l *OpsSandboxOverviewLogic) OpsSandboxOverview() (*types.OpsSandboxOverviewResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSandboxOverview); err != nil {
		return nil, err
	}
	// 2. 读取概览与队列快照
	online, total, inFlight, maxConc := l.svcCtx.Ops.Overview("sandbox")
	sandboxPending, _, _ := l.svcCtx.Ops.QueueSnapshot()
	return &types.OpsSandboxOverviewResp{
		Online: online, Total: total, InFlight: inFlight,
		MaxConcurrent: maxConc, QueuePending: sandboxPending,
	}, nil
}
