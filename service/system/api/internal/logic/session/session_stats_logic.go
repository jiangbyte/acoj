package session

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type SessionStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionStatsLogic {
	return &SessionStatsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SessionStats 汇总 B/C 端在线会话与签发统计。
func (l *SessionStatsLogic) SessionStats() (resp *types.SessionStatsResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.SystemSessionStats); err != nil {
		return nil, err
	}

	// 1. 分别统计 admin / portal 当前在线 token 数
	adminOnline, err := l.svcCtx.SessionStore.CountOnlineTokens(l.ctx)
	if err != nil {
		return nil, err
	}
	bizOnline, err := l.svcCtx.PortalStore.CountOnlineTokens(l.ctx)
	if err != nil {
		return nil, err
	}
	onlineTotal := adminOnline + bizOnline

	// 2. 累计签发（两端相加）
	adminIssued, err := l.svcCtx.SessionStore.IssuedTotal(l.ctx)
	if err != nil {
		return nil, err
	}
	bizIssued, err := l.svcCtx.PortalStore.IssuedTotal(l.ctx)
	if err != nil {
		return nil, err
	}
	issuedTotal := adminIssued + bizIssued

	// 3. 近 1 小时新增签发
	since := time.Now().Add(-time.Hour).Unix()
	admin1h, err := l.svcCtx.SessionStore.IssuedSince(l.ctx, since)
	if err != nil {
		return nil, err
	}
	biz1h, err := l.svcCtx.PortalStore.IssuedSince(l.ctx, since)
	if err != nil {
		return nil, err
	}
	issued1h := admin1h + biz1h

	// 4. B/C 占比（按在线 token）
	var adminPct, bizPct int64
	if onlineTotal > 0 {
		adminPct = adminOnline * 100 / onlineTotal
		bizPct = 100 - adminPct
	}

	return &types.SessionStatsResp{
		OnlineTotal:   convert.Int64ToString(onlineTotal),
		IssuedTotal:   convert.Int64ToString(issuedTotal),
		Issued1h:      convert.Int64ToString(issued1h),
		AdminOnline:   convert.Int64ToString(adminOnline),
		BizOnline:     convert.Int64ToString(bizOnline),
		AdminRatioPct: convert.Int64ToString(adminPct),
		BizRatioPct:   convert.Int64ToString(bizPct),
	}, nil
}
