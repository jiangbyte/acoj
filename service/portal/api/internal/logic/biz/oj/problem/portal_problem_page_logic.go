package problem

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalProblemPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalProblemPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalProblemPageLogic {
	return &PortalProblemPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户题库分页：仅已发布，支持分类/标签/难度筛选。
 */
func (l *PortalProblemPageLogic) PortalProblemPage(req *types.OjProblemPageReq) (resp *types.OjProblemPageResp, err error) {
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	// 1. 组装过滤
	filter := ojmodel.ProblemPageFilter{
		Title:         req.Title,
		ProblemKey:    req.ProblemKey,
		TagName:       req.Tag,
		PublishedOnly: true,
		PublicOnly:    true,
	}
	if s := strings.TrimSpace(req.Difficulty); s != "" {
		if v, e := strconv.ParseInt(s, 10, 64); e == nil {
			filter.Difficulty = &v
		}
	}
	if s := strings.TrimSpace(req.CategoryId); s != "" {
		if cid, e := convert.ParseID(s); e == nil {
			filter.CategoryId = &cid
		}
	}

	// 2. 分页查题并批量补分类名
	rows, total, err := l.svcCtx.OjRepo.PageProblems(l.ctx, page, pageSize, filter)
	if err != nil {
		return nil, err
	}

	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	problemIds := make([]uint64, 0, len(rows))
	catIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		problemIds = append(problemIds, r.Id)
		if r.CategoryId > 0 {
			catIds = append(catIds, r.CategoryId)
		}
	}
	acceptedMap := map[uint64]bool{}
	if uid > 0 {
		acceptedMap, err = l.svcCtx.OjRepo.MapUserAcceptedProblemIds(l.ctx, uid, problemIds)
		if err != nil {
			return nil, err
		}
	}
	catNames, _ := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, catIds)
	tagMap, err := l.svcCtx.OjRepo.MapTagNamesByProblemIds(l.ctx, problemIds)
	if err != nil {
		return nil, err
	}

	items := make([]types.OjProblemInfo, 0, len(rows))
	for i := range rows {
		info := toPortalProblem(&rows[i], tagMap[rows[i].Id], nil, catNames[rows[i].CategoryId])
		info.Description = ""
		info.InputDesc = ""
		info.OutputDesc = ""
		info.Hint = ""
		if uid > 0 {
			info.Solved = "0"
			if acceptedMap[rows[i].Id] {
				info.Solved = "1"
			}
		}
		items = append(items, info)
	}
	return &types.OjProblemPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
