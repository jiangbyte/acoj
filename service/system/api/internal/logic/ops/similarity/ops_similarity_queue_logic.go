// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package similarity

import (
	"context"

	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSimilarityQueueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSimilarityQueueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSimilarityQueueLogic {
	return &OpsSimilarityQueueLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSimilarityQueue 查重提交队列积压快照。
func (l *OpsSimilarityQueueLogic) OpsSimilarityQueue() (*types.OpsSimilarityQueueResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSimilarityQueue); err != nil {
		return nil, err
	}
	// 2. 读取队列快照
	_, p, sampledAt := l.svcCtx.Ops.QueueSnapshot()
	return &types.OpsSimilarityQueueResp{
		Items: []types.OpsQueueItem{{Name: "similarity", Pending: p}}, SampledAt: sampledAt,
	}, nil
}
