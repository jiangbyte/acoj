package submission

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
	bizusermodel "github.com/jiangbyte/acoj/service/system/api/internal/model/biz/user"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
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
 * 管理端提交分页：可筛正式/样例、练习/竞赛来源；默认全部。
 */
func (l *SubmissionPageLogic) SubmissionPage(req *types.OjSubmissionPageReq) (resp *types.OjSubmissionPageResp, err error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjSubmissionPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}

	// 2. 解析过滤：用户/题目/竞赛 ID；非法非空直接 400
	filter := ojmodel.SubmissionPageFilter{
		Language:   req.Language,
		Verdict:    req.Verdict,
		SubmitKind: ojmodel.ParseSubmitKindFilter(req.SubmitKind),
		Source:     req.Source,
	}
	if s := strings.TrimSpace(req.UserId); s != "" {
		v, e := convert.ParseID(s)
		if e != nil || v == 0 {
			return nil, errorx.New(400, "用户 ID 无效")
		}
		filter.UserId = &v
	}
	if s := strings.TrimSpace(req.ProblemId); s != "" {
		v, e := convert.ParseID(s)
		if e != nil || v == 0 {
			return nil, errorx.New(400, "题目 ID 无效")
		}
		filter.ProblemId = &v
	}
	if s := strings.TrimSpace(req.ContestId); s != "" {
		v, e := convert.ParseID(s)
		if e != nil || v == 0 {
			return nil, errorx.New(400, "竞赛 ID 无效")
		}
		filter.ContestId = &v
	}

	// 3. 分页查询（不含源码）
	rows, total, err := l.svcCtx.OjRepo.PageSubmissions(l.ctx, page, pageSize, filter)
	if err != nil {
		return nil, err
	}

	// 4. 批量补题号/标题与竞赛标题，禁止循环内单查
	problemIds := make([]uint64, 0, len(rows))
	contestIds := make([]uint64, 0, len(rows))
	userIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		problemIds = append(problemIds, r.ProblemId)
		userIds = append(userIds, r.UserId)
		if r.ContestId > 0 {
			contestIds = append(contestIds, r.ContestId)
		}
	}
	problemMap, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, problemIds)
	if err != nil {
		return nil, err
	}
	contestTitleMap, err := l.svcCtx.OjRepo.MapContestTitlesByIds(l.ctx, contestIds)
	if err != nil {
		return nil, err
	}
	userMap, err := l.svcCtx.Repo.BizUser.MapBriefByIds(l.ctx, userIds)
	if err != nil {
		return nil, err
	}

	// 5. 组装响应，标明练习/竞赛来源
	items := make([]types.OjSubmissionInfo, 0, len(rows))
	for _, r := range rows {
		item := toSubmissionInfo(r, problemMap, contestTitleMap, userMap, false)
		items = append(items, item)
	}
	return &types.OjSubmissionPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}

/** toSubmissionInfo 组装提交对外信息；withSource 为 true 时带源码。 */
func toSubmissionInfo(r ojmodel.OjSubmission, problemMap map[uint64]ojmodel.OjProblem, contestTitleMap map[uint64]string, userMap map[uint64]bizusermodel.BizUser, withSource bool) types.OjSubmissionInfo {
	item := types.OjSubmissionInfo{
		Id: convert.FormatID(r.Id), UserId: convert.FormatID(r.UserId),
		ProblemId: convert.FormatID(r.ProblemId),
		Source:    ojmodel.FormatSubmitSource(r.ContestId),
		ContestId: convert.FormatID(r.ContestId),
		Language:  r.Language, SubmitKind: ojmodel.FormatSubmitKind(r.SubmitKind),
		Status: strconv.FormatInt(r.Status, 10), Verdict: r.Verdict,
		TimeMs: strconv.FormatInt(r.TimeMs, 10), MemoryKb: strconv.FormatInt(r.MemoryKb, 10),
		PassCount: strconv.FormatInt(r.PassCount, 10), TotalCount: strconv.FormatInt(r.TotalCount, 10),
		JudgeMessage: r.JudgeMessage,
		CreatedAt:    convert.TimeToString(r.CreatedAt), UpdatedAt: convert.TimeToString(r.UpdatedAt),
	}
	if withSource {
		item.SourceCode = r.SourceCode
	}
	if p, ok := problemMap[r.ProblemId]; ok {
		item.ProblemKey = p.ProblemKey
		item.ProblemTitle = p.Title
	}
	if r.ContestId > 0 {
		item.ContestTitle = contestTitleMap[r.ContestId]
	}
	if u, ok := userMap[r.UserId]; ok {
		item.Username = u.Username
		item.Nickname = u.Nickname
	}
	return item
}
