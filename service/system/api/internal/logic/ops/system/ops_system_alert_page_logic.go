// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package system

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSystemAlertPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSystemAlertPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSystemAlertPageLogic {
	return &OpsSystemAlertPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSystemAlertPage 告警事件分页（按时间倒序）。
func (l *OpsSystemAlertPageLogic) OpsSystemAlertPage(req *types.OpsSystemAlertPageReq) (*types.OpsSystemAlertPageResp, error) {
	// 1. 权限校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSystemAlertPage); err != nil {
		return nil, err
	}
	// 2. 解析分页参数并兜底
	page, pageSize := 1, 20
	if v, err := strconv.Atoi(req.Page); err == nil && v > 0 {
		page = v
	}
	if v, err := strconv.Atoi(req.PageSize); err == nil && v > 0 {
		pageSize = v
	}
	if pageSize > 100 {
		pageSize = 100
	}
	// 3. 读取告警事件
	items, total, err := l.svcCtx.Ops.AlertPage(page, pageSize)
	if err != nil {
		return nil, err
	}
	return &types.OpsSystemAlertPageResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.Itoa(total),
	}, nil
}
