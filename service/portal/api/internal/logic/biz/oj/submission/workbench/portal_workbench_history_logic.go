package workbench

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalWorkbenchHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalWorkbenchHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalWorkbenchHistoryLogic {
	return &PortalWorkbenchHistoryLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 工作台「提交历史」：本人 + 指定题目；有 contest_id 仅该竞赛，否则仅练习。
 */
func (l *PortalWorkbenchHistoryLogic) PortalWorkbenchHistory(req *types.OjWorkbenchHistoryReq) (*types.OjWorkbenchHistoryResp, error) {
	// 1. 登录与分页
	uid, err := convert.ParseID(reqctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}

	// 2. 题目必填
	problemId, err := convert.ParseID(req.ProblemId)
	if err != nil || problemId == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	problem, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, problemId)
	if err != nil {
		return nil, err
	}
	if problem == nil {
		return nil, errorx.New(404, "题目不存在")
	}

	// 3. 竞赛上下文：有 contest_id 则校验绑定并只查该赛；无则只查练习
	filter := ojmodel.SubmissionPageFilter{
		UserId: &uid, ProblemId: &problemId,
	}
	var contestTitle string
	if s := strings.TrimSpace(req.ContestId); s != "" {
		cid, e := convert.ParseID(s)
		if e != nil || cid == 0 {
			return nil, errorx.New(400, "竞赛 ID 无效")
		}
		contest, e := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
		if e != nil || contest == nil || contest.Status == ojmodel.ContestStatusDraft {
			return nil, errorx.New(404, "竞赛不存在")
		}
		// 私有赛未报名不可查历史
		if contest.Visibility == ojmodel.ContestVisibilityPrivate {
			reg, e := l.svcCtx.OjRepo.FindContestRegistration(l.ctx, cid, uid)
			if e != nil {
				return nil, e
			}
			if reg == nil {
				return nil, errorx.New(404, "竞赛不存在")
			}
		}
		cp, e := l.svcCtx.OjRepo.FindContestProblem(l.ctx, cid, problemId)
		if e != nil {
			return nil, e
		}
		if cp == nil {
			return nil, errorx.New(400, "题目不属于本竞赛")
		}
		filter.ContestId = &cid
		if titles, e := l.svcCtx.OjRepo.MapContestTitlesByIds(l.ctx, []uint64{cid}); e == nil {
			contestTitle = titles[cid]
		}
	} else {
		// 练习页历史不混入竞赛提交；私有题不进公开练习
		if problem.Status != ojmodel.ProblemStatusPublished || problem.Visibility != ojmodel.ProblemVisibilityPublic {
			return nil, errorx.New(404, "题目不存在或未发布")
		}
		filter.Source = ojmodel.SubmitSourceProblem
	}

	rows, total, err := l.svcCtx.OjRepo.PageSubmissions(l.ctx, page, pageSize, filter)
	if err != nil {
		return nil, err
	}

	// 4. 组装精简项并标明来源
	items := make([]types.OjWorkbenchHistoryItem, 0, len(rows))
	for _, r := range rows {
		item := types.OjWorkbenchHistoryItem{
			Id:           convert.FormatID(r.Id),
			Source:       ojmodel.FormatSubmitSource(r.ContestId),
			ContestId:    convert.FormatID(r.ContestId),
			Language:     r.Language,
			SubmitKind:   ojmodel.FormatSubmitKind(r.SubmitKind),
			Status:       ojmodel.FormatSubmissionStatus(r.Status),
			Verdict:      r.Verdict,
			TimeMs:       strconv.FormatInt(r.TimeMs, 10),
			MemoryKb:     strconv.FormatInt(r.MemoryKb, 10),
			PassCount:    strconv.FormatInt(r.PassCount, 10),
			TotalCount:   strconv.FormatInt(r.TotalCount, 10),
			SourcePublic: strconv.FormatInt(r.SourcePublic, 10),
			CreatedAt:    convert.TimeToString(r.CreatedAt),
		}
		if r.ContestId > 0 {
			item.ContestTitle = contestTitle
		}
		items = append(items, item)
	}
	return &types.OjWorkbenchHistoryResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
