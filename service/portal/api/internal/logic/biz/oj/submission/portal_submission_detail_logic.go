package submission

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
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
 * 门户公开评测详情：只开放题库正式提交；竞赛提交不在此入口，样例仅本人。
 */
func (l *PortalSubmissionDetailLogic) PortalSubmissionDetail(req *types.OjSubmissionDetailReq) (resp *types.OjSubmissionDetailResp, err error) {
	// 1. 登录校验
	uid, err := convert.ParseID(reqctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "提交 ID 无效")
	}

	// 2. 取提交；竞赛提交默认不开放门户公开详情；关闭 portal_show_submission 时禁止看他人竞赛提交；样例仅本人
	row, err := l.svcCtx.OjRepo.FindSubmission(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "提交不存在")
	}
	isOwner := row.UserId == uid
	if row.ContestId > 0 {
		// 竞赛提交不开放门户公开详情（本人走工作台）；关闭开关时对他人明确 403
		if !isOwner {
			c, e := l.svcCtx.OjRepo.FindContestById(l.ctx, row.ContestId)
			if e != nil || c == nil || c.PortalShowSubmission != 1 {
				return nil, errorx.New(403, "赛期暂不开放他人提交")
			}
		}
		return nil, errorx.New(404, "提交不存在")
	}
	if row.SubmitKind == ojmodel.SubmitKindSample && !isOwner {
		return nil, errorx.New(404, "提交不存在")
	}

	// 3. 组装基础信息 + 来源
	sub := types.OjSubmissionInfo{
		Id: convert.FormatID(row.Id), UserId: convert.FormatID(row.UserId),
		ProblemId: convert.FormatID(row.ProblemId),
		Source:    ojmodel.FormatSubmitSource(row.ContestId),
		ContestId: convert.FormatID(row.ContestId),
		Language:  row.Language, SubmitKind: ojmodel.FormatSubmitKind(row.SubmitKind),
		Status: ojmodel.FormatSubmissionStatus(row.Status), Verdict: row.Verdict,
		TimeMs: strconv.FormatInt(row.TimeMs, 10), MemoryKb: strconv.FormatInt(row.MemoryKb, 10),
		PassCount: strconv.FormatInt(row.PassCount, 10), TotalCount: strconv.FormatInt(row.TotalCount, 10),
		JudgeMessage: row.JudgeMessage, SourcePublic: strconv.FormatInt(row.SourcePublic, 10),
		CreatedAt: convert.TimeToString(row.CreatedAt),
	}
	if isOwner || row.SourcePublic == 1 {
		sub.SourceCode = row.SourceCode
	}
	if p, _ := l.svcCtx.OjRepo.FindProblemById(l.ctx, row.ProblemId); p != nil {
		sub.ProblemKey, sub.ProblemTitle = p.ProblemKey, p.Title
	}
	if row.ContestId > 0 {
		if titles, e := l.svcCtx.OjRepo.MapContestTitlesByIds(l.ctx, []uint64{row.ContestId}); e == nil {
			sub.ContestTitle = titles[row.ContestId]
		}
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

	// 4. 测点列表
	cases, _ := l.svcCtx.OjRepo.ListSubmissionCases(l.ctx, id)
	caseInfos := make([]types.OjSubmissionCase, 0, len(cases))
	for _, c := range cases {
		caseInfos = append(caseInfos, types.OjSubmissionCase{
			CaseKey: c.CaseKey, Verdict: c.Verdict,
			TimeMs: strconv.FormatInt(c.TimeMs, 10), MemoryKb: strconv.FormatInt(c.MemoryKb, 10), Message: c.Message,
		})
	}
	return &types.OjSubmissionDetailResp{Submission: sub, Cases: caseInfos}, nil
}
