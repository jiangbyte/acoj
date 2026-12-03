package submission

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/convert"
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
 * 门户「评测状态」分页：只展示题库正式提交；竞赛提交仅管理端可见。
 */
func (l *PortalSubmissionPageLogic) PortalSubmissionPage(req *types.PortalSubmissionPageReq) (resp *types.PortalSubmissionPageResp, err error) {
	// 1. 分页参数
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	// 2. 解析用户过滤：mine 优先；否则可用 user_id 看指定用户公开记录
	var userId *uint64
	if strings.TrimSpace(req.Mine) == "1" {
		uid, e := idconvert.ParseID(authctx.UserId(l.ctx))
		if e != nil || uid == 0 {
			return nil, errorx.New(401, "请先登录")
		}
		userId = &uid
	} else if s := strings.TrimSpace(req.UserId); s != "" {
		v, e := idconvert.ParseID(s)
		if e != nil || v == 0 {
			return nil, errorx.New(400, "用户 ID 无效")
		}
		userId = &v
	}

	// 3. 题目过滤（非法直接 400）
	var problemId *uint64
	if s := strings.TrimSpace(req.ProblemId); s != "" {
		v, e := idconvert.ParseID(s)
		if e != nil || v == 0 {
			return nil, errorx.New(400, "题目 ID 无效")
		}
		problemId = &v
	}

	// 4. 强制仅题库正式提交；竞赛提交不进门户公开评测板（含 mine）
	kind := ojmodel.SubmitKindFormal
	rows, total, err := l.svcCtx.OjRepo.PageSubmissions(l.ctx, page, pageSize, ojmodel.SubmissionPageFilter{
		UserId: userId, ProblemId: problemId,
		Language: req.Language, Verdict: req.Verdict,
		SubmitKind: &kind, Source: ojmodel.SubmitSourceProblem,
	})
	if err != nil {
		return nil, err
	}

	// 5. 批量补题目与用户公开信息，禁止循环内单查
	problemIds := make([]uint64, 0, len(rows))
	userIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		problemIds = append(problemIds, r.ProblemId)
		userIds = append(userIds, r.UserId)
	}
	problemMap, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, problemIds)
	if err != nil {
		return nil, err
	}
	userMap, err := l.svcCtx.BizUser.MapPublicBriefByIds(l.ctx, userIds)
	if err != nil {
		return nil, err
	}

	// 6. 组装响应（来源固定为题目提交）
	items := make([]types.PortalSubmissionInfo, 0, len(rows))
	for _, r := range rows {
		item := types.PortalSubmissionInfo{
			Id:           idconvert.FormatID(r.Id),
			UserId:       idconvert.FormatID(r.UserId),
			ProblemId:    idconvert.FormatID(r.ProblemId),
			Source:       ojmodel.SubmitSourceProblem,
			ContestId:    "0",
			Language:     r.Language,
			SubmitKind:   ojmodel.FormatSubmitKind(r.SubmitKind),
			Status:       ojmodel.FormatSubmissionStatus(r.Status),
			Verdict:      r.Verdict,
			TimeMs:       strconv.FormatInt(r.TimeMs, 10),
			MemoryKb:     strconv.FormatInt(r.MemoryKb, 10),
			PassCount:    strconv.FormatInt(r.PassCount, 10),
			TotalCount:   strconv.FormatInt(r.TotalCount, 10),
			JudgeMessage: r.JudgeMessage,
			CreatedAt:    convert.TimeToString(r.CreatedAt),
		}
		if p, ok := problemMap[r.ProblemId]; ok {
			item.ProblemKey, item.ProblemTitle = p.ProblemKey, p.Title
		}
		if u, ok := userMap[r.UserId]; ok && u.Status == 1 {
			item.Nickname = u.Nickname
			if item.Nickname == "" {
				item.Nickname = "用户"
			}
		} else {
			item.Nickname = "已注销"
			item.UserId = ""
		}
		items = append(items, item)
	}
	return &types.PortalSubmissionPageResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.FormatInt(total, 10),
	}, nil
}
