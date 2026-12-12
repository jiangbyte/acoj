// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package sandbox

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSandboxNodesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSandboxNodesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSandboxNodesLogic {
	return &OpsSandboxNodesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSandboxNodes 沙箱节点心跳/容量/健康/路由快照。
func (l *OpsSandboxNodesLogic) OpsSandboxNodes() (*types.OpsSandboxNodesResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSandboxNodes); err != nil {
		return nil, err
	}
	// 2. 读取采集器写入的节点快照并统计在线数
	nodes, err := l.svcCtx.Ops.Nodes("sandbox")
	if err != nil {
		return nil, err
	}
	online := 0
	for _, n := range nodes {
		if n.Healthy == "1" {
			online++
		}
	}
	return &types.OpsSandboxNodesResp{
		Items: nodes, Online: strconv.Itoa(online), Total: strconv.Itoa(len(nodes)),
	}, nil
}
