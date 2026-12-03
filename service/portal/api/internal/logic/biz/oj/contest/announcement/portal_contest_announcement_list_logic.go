package announcement

import (
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"context"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestAnnouncementListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestAnnouncementListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestAnnouncementListLogic {
	return &PortalContestAnnouncementListLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户已发布公告列表（可见性同竞赛详情）。
 */
func (l *PortalContestAnnouncementListLogic) PortalContestAnnouncementList(req *types.PortalContestAnnouncementListReq) (*types.PortalContestAnnouncementListResp, error) {
	// 1. 竞赛可见性
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return nil, errorx.New(404, "竞赛不存在")
	}
	if err := shared.RequireContestVisible(l.ctx, l.svcCtx, c); err != nil {
		return nil, err
	}

	// 2. 已发布公告
	rows, err := l.svcCtx.OjRepo.ListPublishedContestAnnouncements(l.ctx, cid)
	if err != nil {
		return nil, err
	}
	items := make([]types.PortalContestAnnouncementItem, 0, len(rows))
	for _, r := range rows {
		it := types.PortalContestAnnouncementItem{
			Id:      idconvert.FormatID(r.Id),
			Title:   r.Title,
			Content: r.Content,
		}
		if r.PublishAt != nil {
			it.PublishAt = convert.TimeToString(*r.PublishAt)
		}
		items = append(items, it)
	}
	return &types.PortalContestAnnouncementListResp{Items: items}, nil
}
