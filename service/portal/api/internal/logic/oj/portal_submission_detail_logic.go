package oj

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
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

/**
 * 正式提交详情：登录用户可看结果与测点；源码仅本人可见。样例提交仅本人可看。
 */
func (l *PortalSubmissionDetailLogic) PortalSubmissionDetail(req *types.PortalSubmissionDetailReq) (resp *types.PortalSubmissionDetailResp, err error) {
	// 1. 登录校验
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "提交 ID 无效")
	}

	// 2. 取提交；样例仅本人；正式允许他人看结果
	row, err := l.svcCtx.OjRepo.FindSubmission(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "提交不存在")
	}
	isOwner := row.UserId == uid
	if row.SubmitKind == ojmodel.SubmitKindSample && !isOwner {
		return nil, errorx.New(404, "提交不存在")
	}

	// 3. 组装基础信息 + 公开用户字段
	sub := types.PortalSubmissionInfo{
		Id: idconvert.FormatID(row.Id), UserId: idconvert.FormatID(row.UserId),
		ProblemId: idconvert.FormatID(row.ProblemId),
		Language:  row.Language, SubmitKind: formatSubmitKind(row.SubmitKind),
		Status: formatSubmissionStatus(row.Status), Verdict: row.Verdict,
		TimeMs: strconv.FormatInt(row.TimeMs, 10), MemoryKb: strconv.FormatInt(row.MemoryKb, 10),
		PassCount: strconv.FormatInt(row.PassCount, 10), TotalCount: strconv.FormatInt(row.TotalCount, 10),
		JudgeMessage: row.JudgeMessage, CreatedAt: formatTime(row.CreatedAt),
	}
	if isOwner {
		sub.SourceCode = row.SourceCode
	}
	if p, _ := l.svcCtx.OjRepo.FindProblemById(l.ctx, row.ProblemId); p != nil {
		sub.ProblemKey, sub.ProblemTitle = p.ProblemKey, p.Title
	}
	if umap, e := l.svcCtx.BizUser.MapPublicBriefByIds(l.ctx, []uint64{row.UserId}); e == nil {
		if u, ok := umap[row.UserId]; ok && u.Status == 1 {
			sub.Nickname = u.Nickname
			if sub.Nickname == "" {
				sub.Nickname = "用户"
			}
		} else {
			sub.Nickname = "已注销"
			sub.UserId = ""
		}
	}

	// 4. 测点列表（正式提交公开可见；样例仅本人已在上面拦截）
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
