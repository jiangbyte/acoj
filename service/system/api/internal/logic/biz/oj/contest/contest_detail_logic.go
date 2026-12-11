package contest

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestDetailLogic {
	return &ContestDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 竞赛详情（含组题列表）。
 */
func (l *ContestDetailLogic) ContestDetail(req *types.OjContestDetailReq) (resp *types.OjContestInfo, err error) {
	// 1. 权限与加载
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestDetail); err != nil {
		return nil, err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindContestById(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}

	// 2. 组题 + 题目摘要（批量，禁止 N+1）
	cps, err := l.svcCtx.OjRepo.ListContestProblems(l.ctx, id)
	if err != nil {
		return nil, err
	}
	pids := make([]uint64, 0, len(cps))
	for _, cp := range cps {
		pids = append(pids, cp.ProblemId)
	}
	brief, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, pids)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjContestProblemItem, 0, len(cps))
	for _, cp := range cps {
		it := types.OjContestProblemItem{
			Id:        convert.FormatID(cp.Id),
			ProblemId: convert.FormatID(cp.ProblemId),
			Label:     cp.Label,
			Score:     strconv.FormatInt(cp.Score, 10),
			Sort:      strconv.FormatInt(cp.Sort, 10),
		}
		if p, ok := brief[cp.ProblemId]; ok {
			it.ProblemKey = p.ProblemKey
			it.ProblemTitle = p.Title
		}
		items = append(items, it)
	}

	// 3. 报名人数
	regMap, err := l.svcCtx.OjRepo.CountContestRegistrations(l.ctx, []uint64{id})
	if err != nil {
		return nil, err
	}
	info := toContestInfo(row, int64(len(cps)), regMap[id], items)
	return &info, nil
}
