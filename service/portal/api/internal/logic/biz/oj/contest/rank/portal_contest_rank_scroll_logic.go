package rank

import (
	"context"
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"strconv"
	"time"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	bizuser "github.com/jiangbyte/acoj/service/portal/api/internal/model/biz/user"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

const portalScrollBoardMaxRegistrations = 500

type PortalContestRankScrollLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestRankScrollLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestRankScrollLogic {
	return &PortalContestRankScrollLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户 ACM 滚榜：可见性同榜单；仅已结束 ACM。
 */
func (l *PortalContestRankScrollLogic) PortalContestRankScroll(req *types.PortalContestRankScrollReq) (*types.PortalContestRankScrollResp, error) {
	// 1. 竞赛校验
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
	if c.PortalShowRank != 1 {
		return nil, errorx.New(403, "赛期暂不开放榜单")
	}
	now := time.Now()
	if ojmodel.ContestPhase(c, now) != "ended" {
		return nil, errorx.New(400, "竞赛未结束，暂不可滚榜")
	}
	if c.Mode != ojmodel.ContestModeACM {
		return nil, errorx.New(400, "仅 ACM 竞赛支持滚榜")
	}

	// 2. 报名规模硬顶
	regMap, err := l.svcCtx.OjRepo.CountContestRegistrations(l.ctx, []uint64{cid})
	if err != nil {
		return nil, err
	}
	if regMap[cid] > portalScrollBoardMaxRegistrations {
		return nil, errorx.New(400, "报名人数过多，暂不支持滚榜")
	}

	// 3. 一次提交：封榜板 / 终榜 / 揭晓事件
	probs, err := l.svcCtx.OjRepo.ListContestProblems(l.ctx, cid)
	if err != nil {
		return nil, err
	}
	subs, err := l.svcCtx.OjRepo.ListContestSubmissionsForRank(l.ctx, cid)
	if err != nil {
		return nil, err
	}
	freezeAt := ojmodel.ContestFreezeAt(c)
	optsBase := ojmodel.RankOptions{
		Mode:           c.Mode,
		PenaltyMinutes: c.PenaltyMinutes,
		OiScorePolicy:  c.OiScorePolicy,
		Problems:       probs,
		StartAt:        c.StartAt,
		Now:            now,
	}
	frozenOpts := optsBase
	if !freezeAt.IsZero() {
		frozenOpts.FreezeAt = freezeAt
		frozenOpts.Now = freezeAt.Add(time.Millisecond)
	}
	frozenRows := ojmodel.BuildContestRank(subs, frozenOpts)
	finalRows := ojmodel.BuildContestRank(subs, optsBase)
	events := ojmodel.CollectScrollRevealEvents(subs, probs, freezeAt, c.EndAt)

	uidSet := make(map[uint64]struct{}, len(finalRows)+len(events))
	for _, r := range finalRows {
		uidSet[r.UserId] = struct{}{}
	}
	for _, r := range frozenRows {
		uidSet[r.UserId] = struct{}{}
	}
	for _, e := range events {
		uidSet[e.UserId] = struct{}{}
	}
	uids := make([]uint64, 0, len(uidSet))
	for id := range uidSet {
		uids = append(uids, id)
	}
	umap, err := l.svcCtx.BizUser.MapPublicBriefByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}

	labels := make([]string, 0, len(probs))
	for _, p := range probs {
		labels = append(labels, p.Label)
	}
	return &types.PortalContestRankScrollResp{
		ProblemLabels: labels,
		FreezeAt:      convert.TimeToString(freezeAt),
		Mode:          c.Mode,
		FrozenItems:   mapPortalScrollRankRows(frozenRows, umap),
		FinalItems:    mapPortalScrollRankRows(finalRows, umap),
		Events:        mapPortalScrollEvents(events, umap),
	}, nil
}

func mapPortalScrollRankRows(rows []ojmodel.RankRow, umap map[uint64]bizuser.BizUser) []types.PortalContestRankRow {
	items := make([]types.PortalContestRankRow, 0, len(rows))
	for i, r := range rows {
		it := types.PortalContestRankRow{
			Rank:    strconv.Itoa(i + 1),
			UserId:  idconvert.FormatID(r.UserId),
			Solved:  strconv.FormatInt(r.Solved, 10),
			Penalty: strconv.FormatInt(r.Penalty, 10),
			Score:   strconv.FormatInt(r.Score, 10),
			Cells:   make([]types.PortalContestRankCell, 0, len(r.Cells)),
		}
		if u, ok := umap[r.UserId]; ok {
			it.Nickname = u.Nickname
			it.Username = u.Nickname
		}
		for _, cell := range r.Cells {
			fb := "0"
			if cell.FirstBlood {
				fb = "1"
			}
			it.Cells = append(it.Cells, types.PortalContestRankCell{
				Label:      cell.Label,
				Score:      strconv.FormatInt(cell.Score, 10),
				Attempts:   strconv.FormatInt(cell.Attempts, 10),
				Penalty:    strconv.FormatInt(cell.Penalty, 10),
				AcceptedAt: convert.TimeToString(cell.AcceptedAt),
				Verdict:    cell.Verdict,
				FirstBlood: fb,
			})
		}
		items = append(items, it)
	}
	return items
}

func mapPortalScrollEvents(events []ojmodel.ScrollRevealEvent, umap map[uint64]bizuser.BizUser) []types.PortalContestRankScrollEvent {
	out := make([]types.PortalContestRankScrollEvent, 0, len(events))
	for _, e := range events {
		it := types.PortalContestRankScrollEvent{
			UserId:     idconvert.FormatID(e.UserId),
			Label:      e.Label,
			AcceptedAt: convert.TimeToString(e.AcceptedAt),
		}
		if u, ok := umap[e.UserId]; ok {
			it.Nickname = u.Nickname
		}
		out = append(out, it)
	}
	return out
}
