package submission

import (
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalWorkbenchResultLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalWorkbenchResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalWorkbenchResultLogic {
	return &PortalWorkbenchResultLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 工作台「评测结果」：本人提交摘要（含源码）+ 测点 verdict 聚合，不返回逐测点明细。
 */
func (l *PortalWorkbenchResultLogic) PortalWorkbenchResult(req *types.PortalWorkbenchResultReq) (*types.PortalWorkbenchResultResp, error) {
	// 1. 登录与提交 ID
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	sid, err := idconvert.ParseID(req.Id)
	if err != nil || sid == 0 {
		return nil, errorx.New(400, "提交 ID 无效")
	}

	// 2. 仅允许查看本人提交（含源码，供历史回看/回填编辑器）
	row, err := l.svcCtx.OjRepo.FindSubmission(l.ctx, sid)
	if err != nil {
		return nil, err
	}
	if row == nil || row.UserId != uid {
		return nil, errorx.New(404, "提交不存在")
	}

	// 3. 服务端聚合测点 verdict，不返回逐测点明细
	verdicts, err := l.svcCtx.OjRepo.ListSubmissionVerdicts(l.ctx, sid)
	if err != nil {
		return nil, err
	}
	countByVerdict := make(map[string]int64, 8)
	order := make([]string, 0, 8)
	for _, raw := range verdicts {
		v := raw
		if v == "" {
			v = "-"
		}
		if _, ok := countByVerdict[v]; !ok {
			order = append(order, v)
		}
		countByVerdict[v]++
	}
	stats := make([]types.PortalWorkbenchCaseStat, 0, len(order))
	for _, v := range order {
		stats = append(stats, types.PortalWorkbenchCaseStat{
			Verdict: v,
			Count:   strconv.FormatInt(countByVerdict[v], 10),
		})
	}

	// 4. 组装结果（本人可见源码；标明练习/竞赛来源；仍不返回逐测点）
	result := types.PortalWorkbenchResult{
		Id:           idconvert.FormatID(row.Id),
		Source:       ojmodel.FormatSubmitSource(row.ContestId),
		ContestId:    idconvert.FormatID(row.ContestId),
		Language:     row.Language,
		SubmitKind:   ojmodel.FormatSubmitKind(row.SubmitKind),
		Status:       ojmodel.FormatSubmissionStatus(row.Status),
		Verdict:      row.Verdict,
		TimeMs:       strconv.FormatInt(row.TimeMs, 10),
		MemoryKb:     strconv.FormatInt(row.MemoryKb, 10),
		PassCount:    strconv.FormatInt(row.PassCount, 10),
		TotalCount:   strconv.FormatInt(row.TotalCount, 10),
		JudgeMessage: row.JudgeMessage,
		SourceCode:   row.SourceCode,
		CreatedAt:    convert.TimeToString(row.CreatedAt),
	}
	if row.ContestId > 0 {
		if titles, e := l.svcCtx.OjRepo.MapContestTitlesByIds(l.ctx, []uint64{row.ContestId}); e == nil {
			result.ContestTitle = titles[row.ContestId]
		}
	}
	return &types.PortalWorkbenchResultResp{Result: result, CaseStats: stats}, nil
}
