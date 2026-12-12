// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package similarity

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSimilarityNodesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSimilarityNodesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSimilarityNodesLogic {
	return &OpsSimilarityNodesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSimilarityNodes 相似节点状态快照。
func (l *OpsSimilarityNodesLogic) OpsSimilarityNodes() (*types.OpsSimilarityNodesResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSimilarityNodes); err != nil {
		return nil, err
	}
	// 2. 读取采集器写入的节点快照并统计在线数
	nodes, err := l.svcCtx.Ops.Nodes("similarity")
	if err != nil {
		return nil, err
	}
	online := 0
	for _, n := range nodes {
		if n.Healthy == "1" {
			online++
		}
	}
	return &types.OpsSimilarityNodesResp{
		Items: nodes, Online: strconv.Itoa(online), Total: strconv.Itoa(len(nodes)),
	}, nil
}
