package oj

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalSubmissionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalSubmissionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalSubmissionPageLogic {
	return &PortalSubmissionPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户「评测状态」分页：强制仅本人正式提交；样例测试不展示。
 */
func (l *PortalSubmissionPageLogic) PortalSubmissionPage(req *types.PortalSubmissionPageReq) (resp *types.PortalSubmissionPageResp, err error) {
	// 1. 登录校验：门户提交列表永远只看当前用户（忽略 mine 入参，防止越权窥探他人）
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	// 2. 解析题目过滤；传了但非法则直接 400，避免静默退化成「全量本人提交」
	userId := &uid
	var problemId *uint64
	if s := strings.TrimSpace(req.ProblemId); s != "" {
		v, e := idconvert.ParseID(s)
		if e != nil || v == 0 {
			return nil, errorx.New(400, "题目 ID 无效")
		}
		problemId = &v
	}

	// 3. 仅正式提交；可选语言筛选；仓储已排除 source_code
	kind := ojmodel.SubmitKindFormal
	rows, total, err := l.svcCtx.OjRepo.PageSubmissions(l.ctx, page, pageSize, userId, problemId, req.Language, req.Verdict, &kind)
	if err != nil {
		return nil, err
	}

	// 4. 批量补题号/标题，禁止循环内单条查题目
	problemIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		problemIds = append(problemIds, r.ProblemId)
	}
	problemMap, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, problemIds)
	if err != nil {
		return nil, err
	}

	// 5. 组装响应
	items := make([]types.PortalSubmissionInfo, 0, len(rows))
	for _, r := range rows {
		item := types.PortalSubmissionInfo{
			Id:           idconvert.FormatID(r.Id),
			ProblemId:    idconvert.FormatID(r.ProblemId),
			Language:     r.Language,
			SubmitKind:   formatSubmitKind(r.SubmitKind),
			Status:       formatSubmissionStatus(r.Status),
			Verdict:      r.Verdict,
			TimeMs:       strconv.FormatInt(r.TimeMs, 10),
			MemoryKb:     strconv.FormatInt(r.MemoryKb, 10),
			PassCount:    strconv.FormatInt(r.PassCount, 10),
			TotalCount:   strconv.FormatInt(r.TotalCount, 10),
			JudgeMessage: r.JudgeMessage,
			CreatedAt:    formatTime(r.CreatedAt),
		}
		if p, ok := problemMap[r.ProblemId]; ok {
			item.ProblemKey, item.ProblemTitle = p.ProblemKey, p.Title
		}
		items = append(items, item)
	}
	return &types.PortalSubmissionPageResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.FormatInt(total, 10),
	}, nil
}
