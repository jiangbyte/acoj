package submission

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalSubmissionCalendarLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalSubmissionCalendarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalSubmissionCalendarLogic {
	return &PortalSubmissionCalendarLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 题库正式提交按日聚合：刷题月历 / 贡献热力图共用。
 */
func (l *PortalSubmissionCalendarLogic) PortalSubmissionCalendar(req *types.PortalSubmissionCalendarReq) (*types.PortalSubmissionCalendarResp, error) {
	// 1. 解析目标用户：显式 user_id 优先，否则当前登录用户
	var userId uint64
	if s := strings.TrimSpace(req.UserId); s != "" {
		v, err := idconvert.ParseID(s)
		if err != nil || v == 0 {
			return nil, errorx.New(400, "用户 ID 无效")
		}
		userId = v
	} else {
		uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
		if err != nil || uid == 0 {
			return nil, errorx.New(401, "请先登录")
		}
		userId = uid
	}

	// 2. 解析日期区间（含端点日），跨度 ≤ 400 天
	fromDay, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(req.From), time.Local)
	if err != nil {
		return nil, errorx.New(400, "from 日期无效")
	}
	toDay, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(req.To), time.Local)
	if err != nil {
		return nil, errorx.New(400, "to 日期无效")
	}
	if toDay.Before(fromDay) {
		return nil, errorx.New(400, "日期区间无效")
	}
	days := int(toDay.Sub(fromDay).Hours()/24) + 1
	if days > 400 {
		return nil, errorx.New(400, "日期跨度过大")
	}
	toExclusive := toDay.Add(24 * time.Hour)

	// 3. 按日聚合
	rows, err := l.svcCtx.OjRepo.CountFormalPracticeSubmissionsByDay(l.ctx, userId, fromDay, toExclusive)
	if err != nil {
		return nil, err
	}
	items := make([]types.PortalSubmissionCalendarItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.PortalSubmissionCalendarItem{
			Date:  r.Date,
			Count: strconv.FormatInt(r.Count, 10),
		})
	}
	return &types.PortalSubmissionCalendarResp{Items: items}, nil
}
