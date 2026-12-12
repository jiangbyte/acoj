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

type OpsSandboxQueueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSandboxQueueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSandboxQueueLogic {
	return &OpsSandboxQueueLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSandboxQueue 沙箱提交流队列积压快照。
func (l *OpsSandboxQueueLogic) OpsSandboxQueue() (*types.OpsSandboxQueueResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSandboxQueue); err != nil {
		return nil, err
	}
	// 2. 读取队列快照
	p, _, sampledAt := l.svcCtx.Ops.QueueSnapshot()
	return &types.OpsSandboxQueueResp{
		Items: []types.OpsQueueItem{{Name: "sandbox", Pending: p}}, SampledAt: sampledAt,
	}, nil
}
