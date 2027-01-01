// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package category

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"

	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CategoryPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCategoryPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CategoryPageLogic {
	return &CategoryPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 分类分页（含引用题目数）。
 */
func (l *CategoryPageLogic) CategoryPage(req *types.OjCategoryPageReq) (resp *types.OjCategoryPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjCategoryPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	rows, refCounts, total, err := l.svcCtx.OjRepo.PageCategories(l.ctx, page, pageSize, req.Name)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjCategoryInfo, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.OjCategoryInfo{
			Id:        convert.FormatID(r.Id),
			Name:      r.Name,
			Sort:      strconv.FormatInt(r.Sort, 10),
			RefCount:  strconv.FormatInt(refCounts[r.Id], 10),
			CreatedAt: convert.TimeToString(r.CreatedAt),
			UpdatedAt: convert.TimeToString(r.UpdatedAt),
		})
	}
	return &types.OjCategoryPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
