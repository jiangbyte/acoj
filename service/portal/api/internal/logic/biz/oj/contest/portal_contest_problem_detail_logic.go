package contest

import (
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestProblemDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestProblemDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestProblemDetailLogic {
	return &PortalContestProblemDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 竞赛题面：必须已报名且题目已组入本赛；不走门户公开题库接口。
 */
func (l *PortalContestProblemDetailLogic) PortalContestProblemDetail(req *types.PortalContestProblemDetailReq) (*types.PortalContestProblemDetail, error) {
	// 1. 解析竞赛与题目 ID
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	pid, err := idconvert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}

	// 2. 竞赛可见性；未报名公开赛 403、私有赛 404
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return nil, errorx.New(404, "竞赛不存在")
	}
	if err := shared.RequireContestVisible(l.ctx, l.svcCtx, c); err != nil {
		return nil, err
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	ok, err := shared.ContestRegistered(l.ctx, l.svcCtx, cid, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		if c.Visibility == ojmodel.ContestVisibilityPrivate {
			return nil, errorx.New(404, "竞赛不存在")
		}
		return nil, errorx.New(403, "请先报名竞赛")
	}

	// 3. 题目须已组入本赛
	cp, err := l.svcCtx.OjRepo.FindContestProblem(l.ctx, cid, pid)
	if err != nil {
		return nil, err
	}
	if cp == nil {
		return nil, errorx.New(404, "题目不存在")
	}
	row, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, pid)
	if err != nil || row == nil {
		return nil, errorx.New(404, "题目不存在")
	}

	// 4. 组装赛题题面（含 label/score）
	tags, _ := l.svcCtx.OjRepo.ListTagNames(l.ctx, pid)
	samples, _ := l.svcCtx.OjRepo.ListSamples(l.ctx, pid)
	langs := ojmodel.EffectiveLanguages(row.AllowedLanguages)
	if langs == nil {
		langs = []string{}
	}
	if tags == nil {
		tags = []string{}
	}
	outSamples := make([]types.PortalContestProblemSample, 0, len(samples))
	for _, s := range samples {
		outSamples = append(outSamples, types.PortalContestProblemSample{
			InputText:  s.InputText,
			OutputText: s.OutputText,
		})
	}
	return &types.PortalContestProblemDetail{
		Id:              idconvert.FormatID(row.Id),
		ProblemKey:      row.ProblemKey,
		Title:           row.Title,
		Label:           cp.Label,
		Score:           strconv.FormatInt(cp.Score, 10),
		StatementFormat: row.StatementFormat,
		Description:     row.Description,
		InputDesc:       row.InputDesc,
		OutputDesc:      row.OutputDesc,
		Hint:            row.Hint,
		TimeLimitMs:     strconv.FormatInt(row.TimeLimitMs, 10),
		MemoryLimitMb:   strconv.FormatInt(row.MemoryLimitMb, 10),
		Difficulty:      strconv.FormatInt(row.Difficulty, 10),
		Languages:       langs,
		Tags:            tags,
		Samples:         outSamples,
	}, nil
}
