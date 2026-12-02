package oj

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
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
 * 工作台「提交历史」：本人 + 指定题目，仅返回列表所需精简字段。
 */
func (l *PortalWorkbenchHistoryLogic) PortalWorkbenchHistory(req *types.PortalWorkbenchHistoryReq) (*types.PortalWorkbenchHistoryResp, error) {
	// 1. 登录与分页
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	// 2. 题目必填且须已发布（与题面可见性一致）
	problemId, err := idconvert.ParseID(req.ProblemId)
	if err != nil || problemId == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	problem, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, problemId)
	if err != nil {
		return nil, err
	}
	if problem == nil || problem.Status != ojmodel.ProblemStatusPublished {
		return nil, errorx.New(404, "题目不存在或未发布")
	}

	// 3. 仅查当前用户在该题下的提交
	userId := uid
	pid := problemId
	rows, total, err := l.svcCtx.OjRepo.PageSubmissions(l.ctx, page, pageSize, &userId, &pid, "", "", nil)
	if err != nil {
		return nil, err
	}

	// 4. 组装精简项（无源码、无 judge_message、无题面元数据）
	items := make([]types.PortalWorkbenchHistoryItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.PortalWorkbenchHistoryItem{
			Id:         idconvert.FormatID(r.Id),
			Language:   r.Language,
			SubmitKind: formatSubmitKind(r.SubmitKind),
			Status:     formatSubmissionStatus(r.Status),
			Verdict:    r.Verdict,
			TimeMs:     strconv.FormatInt(r.TimeMs, 10),
			MemoryKb:   strconv.FormatInt(r.MemoryKb, 10),
			PassCount:  strconv.FormatInt(r.PassCount, 10),
			TotalCount: strconv.FormatInt(r.TotalCount, 10),
			CreatedAt:  formatTime(r.CreatedAt),
		})
	}
	return &types.PortalWorkbenchHistoryResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.FormatInt(total, 10),
	}, nil
}
