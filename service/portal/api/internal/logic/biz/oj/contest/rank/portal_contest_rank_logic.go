package rank

import (
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestRankLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestRankLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestRankLogic {
	return &PortalContestRankLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户分页榜单；封榜时观众仅看自己最新。
 */
func (l *PortalContestRankLogic) PortalContestRank(req *types.PortalContestRankReq) (*types.PortalContestRankResp, error) {
	// 1. 竞赛与分页
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}
	if pageSize > 50 {
		pageSize = 50
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return nil, errorx.New(404, "竞赛不存在")
	}
	// 私有赛未报名不可看榜
	if err := shared.RequireContestVisible(l.ctx, l.svcCtx, c); err != nil {
		return nil, err
	}
	if c.PortalShowRank != 1 {
		return nil, errorx.New(403, "赛期暂不开放榜单")
	}

	// 2. 计分
	probs, err := l.svcCtx.OjRepo.ListContestProblems(l.ctx, cid)
	if err != nil {
		return nil, err
	}
	subs, err := l.svcCtx.OjRepo.ListContestSubmissionsForRank(l.ctx, cid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	freezeAt := ojmodel.ContestFreezeAt(c)
	phase := ojmodel.ContestPhase(c, now)
	if phase == "ended" {
		freezeAt = time.Time{}
	}
	viewer, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	rows := ojmodel.BuildContestRank(subs, ojmodel.RankOptions{
		Mode:           c.Mode,
		PenaltyMinutes: c.PenaltyMinutes,
		OiScorePolicy:  c.OiScorePolicy,
		Problems:       probs,
		StartAt:        c.StartAt,
		FreezeAt:       freezeAt,
		ViewerUserId:   viewer,
		Now:            now,
	})

	total := int64(len(rows))
	start := (page - 1) * pageSize
	if start > len(rows) {
		start = len(rows)
	}
	end := start + pageSize
	if end > len(rows) {
		end = len(rows)
	}
	slice := rows[start:end]
	uids := make([]uint64, 0, len(slice))
	for _, r := range slice {
		uids = append(uids, r.UserId)
	}
	umap, err := l.svcCtx.BizUser.MapPublicBriefByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}
	// username 不在 public brief：补 ListByIds 中的 username 字段不够，用 nickname 展示
	labels := make([]string, 0, len(probs))
	for _, p := range probs {
		labels = append(labels, p.Label)
	}
	items := make([]types.PortalContestRankRow, 0, len(slice))
	for i, r := range slice {
		it := types.PortalContestRankRow{
			Rank:    strconv.Itoa(start + i + 1),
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
	frozen := "0"
	if !freezeAt.IsZero() && !now.Before(freezeAt) && phase != "ended" {
		frozen = "1"
	}
	return &types.PortalContestRankResp{
		Items:         items,
		Page:          strconv.Itoa(page),
		PageSize:      strconv.Itoa(pageSize),
		Total:         strconv.FormatInt(total, 10),
		Frozen:        frozen,
		FreezeAt:      convert.TimeToString(freezeAt),
		Mode:          c.Mode,
		ProblemLabels: labels,
	}, nil
}
