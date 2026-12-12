package submission

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type SubmissionDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmissionDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmissionDetailLogic {
	return &SubmissionDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端提交详情：含源码、测点，并标明练习/竞赛来源。
 */
func (l *SubmissionDetailLogic) SubmissionDetail(req *types.OjSubmissionDetailReq) (resp *types.OjSubmissionDetailResp, err error) {
	// 1. 权限与 ID
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjSubmissionDetail); err != nil {
		return nil, err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "提交 ID 无效")
	}

	// 2. 取提交
	row, err := l.svcCtx.OjRepo.FindSubmission(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "提交不存在")
	}

	// 3. 批量补题目/竞赛标题（单条也走统一拼装）
	problemMap := map[uint64]ojmodel.OjProblem{}
	if p, _ := l.svcCtx.OjRepo.FindProblemById(l.ctx, row.ProblemId); p != nil {
		problemMap[p.Id] = *p
	}
	contestTitleMap := map[uint64]string{}
	if row.ContestId > 0 {
		if titles, e := l.svcCtx.OjRepo.MapContestTitlesByIds(l.ctx, []uint64{row.ContestId}); e == nil {
			contestTitleMap = titles
		}
	}
	userMap, err := l.svcCtx.Repo.BizUser.MapBriefByIds(l.ctx, []uint64{row.UserId})
	if err != nil {
		return nil, err
	}
	sub := toSubmissionInfo(*row, problemMap, contestTitleMap, userMap, true)

	// 4. 测点列表
	cases, _ := l.svcCtx.OjRepo.ListSubmissionCases(l.ctx, id)
	caseInfos := make([]types.OjSubmissionCaseInfo, 0, len(cases))
	for _, c := range cases {
		caseInfos = append(caseInfos, types.OjSubmissionCaseInfo{
			CaseKey: c.CaseKey, Verdict: c.Verdict,
			TimeMs: strconv.FormatInt(c.TimeMs, 10), MemoryKb: strconv.FormatInt(c.MemoryKb, 10), Message: c.Message,
		})
	}
	return &types.OjSubmissionDetailResp{Submission: sub, Cases: caseInfos}, nil
}
