// Code scaffolded by goctl. Safe to edit.
package problem

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProblemDebugResultLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemDebugResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemDebugResultLogic {
	return &ProblemDebugResultLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端调试结果轮询：允许查看 sample/debug 提交详情。
 */
func (l *ProblemDebugResultLogic) ProblemDebugResult(req *types.ProblemDebugResultReq) (resp *types.SubmissionDetailResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjProblemUpdate); err != nil {
		return nil, err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "提交 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindSubmission(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "提交不存在")
	}
	if row.SubmitKind != ojmodel.SubmitKindSample && row.SubmitKind != ojmodel.SubmitKindDebug {
		return nil, errorx.New(400, "非调试提交")
	}
	sub := types.SubmissionInfo{
		Id: idconvert.FormatID(row.Id), UserId: idconvert.FormatID(row.UserId),
		ProblemId: idconvert.FormatID(row.ProblemId), Language: row.Language,
		SubmitKind: ojmodel.FormatSubmitKind(row.SubmitKind),
		Status:     strconv.FormatInt(row.Status, 10), Verdict: row.Verdict,
		TimeMs: strconv.FormatInt(row.TimeMs, 10), MemoryKb: strconv.FormatInt(row.MemoryKb, 10),
		PassCount: strconv.FormatInt(row.PassCount, 10), TotalCount: strconv.FormatInt(row.TotalCount, 10),
		JudgeMessage: row.JudgeMessage, SourceCode: row.SourceCode,
		CreatedAt: convert.TimeToString(row.CreatedAt), UpdatedAt: convert.TimeToString(row.UpdatedAt),
	}
	if p, _ := l.svcCtx.OjRepo.FindProblemById(l.ctx, row.ProblemId); p != nil {
		sub.ProblemKey, sub.ProblemTitle = p.ProblemKey, p.Title
	}
	cases, _ := l.svcCtx.OjRepo.ListSubmissionCases(l.ctx, id)
	caseInfos := make([]types.SubmissionCaseInfo, 0, len(cases))
	for _, c := range cases {
		caseInfos = append(caseInfos, types.SubmissionCaseInfo{
			CaseKey: c.CaseKey, Verdict: c.Verdict,
			TimeMs: strconv.FormatInt(c.TimeMs, 10), MemoryKb: strconv.FormatInt(c.MemoryKb, 10), Message: c.Message,
		})
	}
	return &types.SubmissionDetailResp{Submission: sub, Cases: caseInfos}, nil
}
