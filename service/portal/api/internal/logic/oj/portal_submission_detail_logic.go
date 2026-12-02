package oj

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalSubmissionDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalSubmissionDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalSubmissionDetailLogic {
	return &PortalSubmissionDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PortalSubmissionDetailLogic) PortalSubmissionDetail(req *types.PortalSubmissionDetailReq) (resp *types.PortalSubmissionDetailResp, err error) {
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "提交 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindSubmission(l.ctx, id)
	if err != nil || row == nil || row.UserId != uid {
		return nil, errorx.New(404, "提交不存在")
	}
	sub := types.PortalSubmissionInfo{
		Id: idconvert.FormatID(row.Id), ProblemId: idconvert.FormatID(row.ProblemId),
		Language: row.Language, SubmitKind: formatSubmitKind(row.SubmitKind),
		Status: formatSubmissionStatus(row.Status), Verdict: row.Verdict,
		TimeMs: strconv.FormatInt(row.TimeMs, 10), MemoryKb: strconv.FormatInt(row.MemoryKb, 10),
		PassCount: strconv.FormatInt(row.PassCount, 10), TotalCount: strconv.FormatInt(row.TotalCount, 10),
		JudgeMessage: row.JudgeMessage, SourceCode: row.SourceCode, CreatedAt: formatTime(row.CreatedAt),
	}
	if p, _ := l.svcCtx.OjRepo.FindProblemById(l.ctx, row.ProblemId); p != nil {
		sub.ProblemKey, sub.ProblemTitle = p.ProblemKey, p.Title
	}
	cases, _ := l.svcCtx.OjRepo.ListSubmissionCases(l.ctx, id)
	caseInfos := make([]types.PortalSubmissionCase, 0, len(cases))
	for _, c := range cases {
		caseInfos = append(caseInfos, types.PortalSubmissionCase{
			CaseKey: c.CaseKey, Verdict: c.Verdict,
			TimeMs: strconv.FormatInt(c.TimeMs, 10), MemoryKb: strconv.FormatInt(c.MemoryKb, 10), Message: c.Message,
		})
	}
	return &types.PortalSubmissionDetailResp{Submission: sub, Cases: caseInfos}, nil
}
