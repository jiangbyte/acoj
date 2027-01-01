// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package system

import (
	"context"

	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSystemOverviewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSystemOverviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSystemOverviewLogic {
	return &OpsSystemOverviewLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSystemOverview 跨服务健康/容量/延迟/错误率矩阵。
func (l *OpsSystemOverviewLogic) OpsSystemOverview() (*types.OpsSystemOverviewResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSystemOverview); err != nil {
		return nil, err
	}
	// 2. 跨服务健康仅展示应用节点，不展示 postgres/redis/etcd/nats 等依赖。
	snapshot := l.svcCtx.Ops.Health()
	items := make([]types.OpsHealthItem, 0, len(snapshot))
	for _, item := range snapshot {
		if item.Kind == "app" {
			items = append(items, item)
		}
	}
	return &types.OpsSystemOverviewResp{Items: items}, nil
}
