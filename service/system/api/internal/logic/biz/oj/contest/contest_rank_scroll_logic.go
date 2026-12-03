package contest

import (
	"context"
	"strconv"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

const scrollBoardMaxRegistrations = 500

type ContestRankScrollLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestRankScrollLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestRankScrollLogic {
	return &ContestRankScrollLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端 ACM 滚榜数据：封榜快照 + 终榜 + 封榜后 AC 揭晓事件。
 */
func (l *ContestRankScrollLogic) ContestRankScroll(req *types.ContestRankScrollReq) (*types.ContestRankScrollResp, error) {
	// 1. 权限与竞赛校验：仅已结束 ACM
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestRank); err != nil {
		return nil, err
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}
	now := time.Now()
	if ojmodel.ContestPhase(c, now) != "ended" {
		return nil, errorx.New(400, "竞赛未结束，暂不可滚榜")
	}
	if c.Mode != ojmodel.ContestModeACM {
		return nil, errorx.New(400, "仅 ACM 竞赛支持滚榜")
	}

	// 2. 报名规模硬顶，避免全量榜过大
	regMap, err := l.svcCtx.OjRepo.CountContestRegistrations(l.ctx, []uint64{cid})
	if err != nil {
		return nil, err
	}
	if regMap[cid] > scrollBoardMaxRegistrations {
		return nil, errorx.New(400, "报名人数过多，暂不支持滚榜")
	}

	// 3. 一次拉提交，分别计封榜快照与终榜；events 同源过滤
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
	frozenOpts.FreezeAt = freezeAt
	if freezeAt.IsZero() {
		// 无封榜：冻结板等同终榜起点
		frozenOpts.FreezeAt = time.Time{}
	} else {
		// 强制按封榜时刻视角：Now 取封榜后瞬间，保证 frozen 生效
		frozenOpts.Now = freezeAt.Add(time.Millisecond)
	}
	frozenRows := ojmodel.BuildContestRank(subs, frozenOpts)
	finalRows := ojmodel.BuildContestRank(subs, optsBase)
	events := ojmodel.CollectScrollRevealEvents(subs, probs, freezeAt, c.EndAt)

	// 4. 批量昵称 + 组装响应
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
	users, err := l.svcCtx.Repo.BizUser.ListByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}
	umap := make(map[uint64]struct{ Username, Nickname string }, len(users))
	for _, u := range users {
		umap[u.Id] = struct{ Username, Nickname string }{u.Username, u.Nickname}
	}

	labels := make([]string, 0, len(probs))
	for _, p := range probs {
		labels = append(labels, p.Label)
	}
	return &types.ContestRankScrollResp{
		ProblemLabels: labels,
		FreezeAt:      convert.TimeToString(freezeAt),
		Mode:          c.Mode,
		FrozenItems:   mapScrollRankRows(frozenRows, umap),
		FinalItems:    mapScrollRankRows(finalRows, umap),
		Events:        mapScrollEvents(events, umap),
	}, nil
}

func mapScrollRankRows(rows []ojmodel.RankRow, umap map[uint64]struct{ Username, Nickname string }) []types.ContestRankRow {
	items := make([]types.ContestRankRow, 0, len(rows))
	for i, r := range rows {
		it := types.ContestRankRow{
			Rank:    strconv.Itoa(i + 1),
			UserId:  idconvert.FormatID(r.UserId),
			Solved:  strconv.FormatInt(r.Solved, 10),
			Penalty: strconv.FormatInt(r.Penalty, 10),
			Score:   strconv.FormatInt(r.Score, 10),
			Cells:   make([]types.ContestRankCell, 0, len(r.Cells)),
		}
		if u, ok := umap[r.UserId]; ok {
			it.Username = u.Username
			it.Nickname = u.Nickname
		}
		for _, cell := range r.Cells {
			fb := "0"
			if cell.FirstBlood {
				fb = "1"
			}
			it.Cells = append(it.Cells, types.ContestRankCell{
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

func mapScrollEvents(events []ojmodel.ScrollRevealEvent, umap map[uint64]struct{ Username, Nickname string }) []types.ContestRankScrollEvent {
	out := make([]types.ContestRankScrollEvent, 0, len(events))
	for _, e := range events {
		it := types.ContestRankScrollEvent{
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
