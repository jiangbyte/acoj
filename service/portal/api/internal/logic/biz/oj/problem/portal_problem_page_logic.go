package problem

import (
	"context"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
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
func (l *PortalProblemPageLogic) PortalProblemPage(req *types.PortalProblemPageReq) (resp *types.PortalProblemPageResp, err error) {
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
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
		if cid, e := idconvert.ParseID(s); e == nil {
			filter.CategoryId = &cid
		}
	}

	// 2. 分页查题并批量补分类名
	rows, total, err := l.svcCtx.OjRepo.PageProblems(l.ctx, page, pageSize, filter)
	if err != nil {
		return nil, err
	}
	catIds := make([]uint64, 0, len(rows))
	for _, r := range rows {
		if r.CategoryId > 0 {
			catIds = append(catIds, r.CategoryId)
		}
	}
	catNames, _ := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, catIds)

	items := make([]types.PortalProblemInfo, 0, len(rows))
	for i := range rows {
		tags, _ := l.svcCtx.OjRepo.ListTagNames(l.ctx, rows[i].Id)
		info := toPortalProblem(&rows[i], tags, nil, catNames[rows[i].CategoryId])
		info.Description = ""
		info.InputDesc = ""
		info.OutputDesc = ""
		info.Hint = ""
		items = append(items, info)
	}
	return &types.PortalProblemPageResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.FormatInt(total, 10),
	}, nil
}
