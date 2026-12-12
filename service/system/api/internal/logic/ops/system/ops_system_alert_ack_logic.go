// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package system

import (
	"context"
	"strings"

	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpsSystemAlertAckLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpsSystemAlertAckLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpsSystemAlertAckLogic {
	return &OpsSystemAlertAckLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// OpsSystemAlertAck 标记告警事件已确认。
func (l *OpsSystemAlertAckLogic) OpsSystemAlertAck(req *types.OpsSystemAlertAckReq) error {
	// 1. 权限校验与入参校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OpsSystemAlertAck); err != nil {
		return err
	}
	if strings.TrimSpace(req.Id) == "" {
		return errorx.New(400, "告警 ID 无效")
	}
	// 2. 落库（Redis）标记已确认
	return l.svcCtx.Ops.AckAlert(req.Id)
}
