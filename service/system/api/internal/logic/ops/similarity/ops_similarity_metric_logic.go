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

type OpsSimilarityMetricLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSimilarityMetricLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSimilarityMetricLogic {
	return &OpsSimilarityMetricLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSimilarityMetric 查重引擎滚动失败率。
func (l *OpsSimilarityMetricLogic) OpsSimilarityMetric() (*types.OpsSimilarityMetricResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSimilarityMetric); err != nil {
		return nil, err
	}
	// 2. 读取 done/failed 与失败率
	done, failed, rate, windowStart := l.svcCtx.Ops.Metric("similarity")
	return &types.OpsSimilarityMetricResp{
		Done: done, Failed: failed, FailureRate: rate, WindowStartAt: windowStart,
	}, nil
}
