package oj

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type SubmissionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmissionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmissionPageLogic {
	return &SubmissionPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端提交分页：可筛正式/样例，默认全部。
 */
func (l *SubmissionPageLogic) SubmissionPage(req *types.SubmissionPageReq) (resp *types.SubmissionPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjSubmissionPage); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	var userId, problemId *uint64
	if s := strings.TrimSpace(req.UserId); s != "" {
		if v, e := idconvert.ParseID(s); e == nil && v > 0 {
			userId = &v
		}
	}
	if s := strings.TrimSpace(req.ProblemId); s != "" {
		if v, e := idconvert.ParseID(s); e == nil && v > 0 {
			problemId = &v
		}
	}
	kind := parseSubmitKindFilter(req.SubmitKind)
	rows, total, err := l.svcCtx.OjRepo.PageSubmissions(l.ctx, page, pageSize, userId, problemId, req.Language, req.Verdict, kind)
	if err != nil {
		return nil, err
	}
	// 批量补题号/标题，禁止循环内单条查题目
	problemIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		problemIds = append(problemIds, r.ProblemId)
	}
	problemMap, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, problemIds)
	if err != nil {
		return nil, err
	}
	items := make([]types.SubmissionInfo, 0, len(rows))
	for _, r := range rows {
		item := types.SubmissionInfo{
			Id: idconvert.FormatID(r.Id), UserId: idconvert.FormatID(r.UserId),
			ProblemId: idconvert.FormatID(r.ProblemId), Language: r.Language,
			SubmitKind: formatSubmitKind(r.SubmitKind),
			Status: strconv.FormatInt(r.Status, 10), Verdict: r.Verdict,
			TimeMs: strconv.FormatInt(r.TimeMs, 10), MemoryKb: strconv.FormatInt(r.MemoryKb, 10),
			PassCount: strconv.FormatInt(r.PassCount, 10), TotalCount: strconv.FormatInt(r.TotalCount, 10),
			JudgeMessage: r.JudgeMessage, CreatedAt: formatTime(r.CreatedAt), UpdatedAt: formatTime(r.UpdatedAt),
		}
		if p, ok := problemMap[r.ProblemId]; ok {
			item.ProblemKey = p.ProblemKey
			item.ProblemTitle = p.Title
		}
		items = append(items, item)
	}
	return &types.SubmissionPageResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.FormatInt(total, 10),
	}, nil
}
