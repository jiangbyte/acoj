package contest

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestRankLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestRankLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestRankLogic {
	return &ContestRankLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端竞赛榜单（分页切片，全量计分后切页）。
 */
func (l *ContestRankLogic) ContestRank(req *types.ContestRankReq) (*types.ContestRankResp, error) {
	// 1. 权限与竞赛
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestRank); err != nil {
		return nil, err
	}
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
	if err != nil || c == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}

	// 2. 组题 + 提交批量加载后内存计分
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
	rows := ojmodel.BuildContestRank(subs, ojmodel.RankOptions{
		Mode:           c.Mode,
		PenaltyMinutes: c.PenaltyMinutes,
		OiScorePolicy:  c.OiScorePolicy,
		Problems:       probs,
		StartAt:        c.StartAt,
		FreezeAt:       freezeAt,
		Now:            now,
	})

	// 3. 分页切片 + 批量用户信息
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
	items := make([]types.ContestRankRow, 0, len(slice))
	for i, r := range slice {
		it := types.ContestRankRow{
			Rank:    strconv.Itoa(start + i + 1),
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
	frozen := "0"
	if !freezeAt.IsZero() && !now.Before(freezeAt) && phase != "ended" {
		frozen = "1"
	}
	return &types.ContestRankResp{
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
