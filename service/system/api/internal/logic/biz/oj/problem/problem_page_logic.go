package problem

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type ProblemPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemPageLogic {
	return &ProblemPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ProblemPageLogic) ProblemPage(req *types.OjProblemPageReq) (resp *types.OjProblemPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjProblemPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	// 1. 组装可选过滤（状态/难度/分类/标签）
	filter := ojmodel.ProblemPageFilter{
		Title:      req.Title,
		ProblemKey: req.ProblemKey,
		TagName:    req.Tag,
	}
	if s := strings.TrimSpace(req.Status); s != "" {
		v, e := strconv.ParseInt(s, 10, 64)
		if e == nil {
			filter.Status = &v
		}
	}
	if s := strings.TrimSpace(req.Visibility); s != "" {
		v, e := strconv.ParseInt(s, 10, 64)
		if e == nil {
			filter.Visibility = &v
		}
	}
	if s := strings.TrimSpace(req.Difficulty); s != "" {
		v, e := strconv.ParseInt(s, 10, 64)
		if e == nil {
			filter.Difficulty = &v
		}
	}
	if s := strings.TrimSpace(req.CategoryId); s != "" {
		if cid, e := parseCategoryId(s); e == nil {
			filter.CategoryId = &cid
		}
	}

	// 2. 分页查题
	rows, total, err := l.svcCtx.OjRepo.PageProblems(l.ctx, page, pageSize, filter)
	if err != nil {
		return nil, err
	}

	// 3. 批量补测例数与分类名
	ids := make([]uint64, 0, len(rows))
	catIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.Id)
		if r.CategoryId > 0 {
			catIds = append(catIds, r.CategoryId)
		}
	}
	cntMap, _ := l.svcCtx.OjRepo.CountTestcases(l.ctx, ids)
	catNames, _ := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, catIds)
	tagMap, err := l.svcCtx.OjRepo.MapTagNamesByProblemIds(l.ctx, ids)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjProblemInfo, 0, len(rows))
	for i := range rows {
		items = append(items, toProblemInfo(&rows[i], tagMap[rows[i].Id], nil, cntMap[rows[i].Id], catNames[rows[i].CategoryId]))
	}
	return &types.OjProblemPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
