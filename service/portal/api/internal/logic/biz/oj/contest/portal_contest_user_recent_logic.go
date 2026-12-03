package contest

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestUserRecentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestUserRecentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestUserRecentLogic {
	return &PortalContestUserRecentLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 用户主页近期竞赛：按观众可见性过滤私有赛。
 */
func (l *PortalContestUserRecentLogic) PortalContestUserRecent(req *types.PortalContestUserRecentReq) (*types.PortalContestUserRecentResp, error) {
	// 1. 解析主页用户与条数
	profileId, err := idconvert.ParseID(strings.TrimSpace(req.UserId))
	if err != nil || profileId == 0 {
		return nil, errorx.New(400, "用户 ID 无效")
	}
	limit := 5
	if s := strings.TrimSpace(req.Limit); s != "" {
		v, e := strconv.Atoi(s)
		if e != nil || v <= 0 {
			return nil, errorx.New(400, "limit 无效")
		}
		limit = v
	}

	viewerId, _ := idconvert.ParseID(authctx.UserId(l.ctx))

	// 2. 可见列表
	rows, err := l.svcCtx.OjRepo.ListRecentContestsRegisteredByUserVisible(l.ctx, profileId, viewerId, limit)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	items := make([]types.PortalContestItem, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		items = append(items, types.PortalContestItem{
			Id:           idconvert.FormatID(r.Id),
			Title:        r.Title,
			Mode:         r.Mode,
			StartAt:      convert.TimeToString(r.StartAt),
			EndAt:        convert.TimeToString(r.EndAt),
			Phase:        ojmodel.ContestPhase(r, now),
			Visibility:   strconv.FormatInt(r.Visibility, 10),
			RegisterType: strconv.FormatInt(r.RegisterType, 10),
			Registered:   "1",
		})
	}
	return &types.PortalContestUserRecentResp{Items: items}, nil
}
