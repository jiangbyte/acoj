// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package category

import (
	"github.com/jiangbyte/acoj/common/convert"
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/common/perm"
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
func (l *CategoryPageLogic) CategoryPage(req *types.CategoryPageReq) (resp *types.CategoryPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjCategoryPage); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	rows, refCounts, total, err := l.svcCtx.OjRepo.PageCategories(l.ctx, page, pageSize, req.Name)
	if err != nil {
		return nil, err
	}
	items := make([]types.CategoryInfo, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.CategoryInfo{
			Id:        idconvert.FormatID(r.Id),
			Name:      r.Name,
			Sort:      strconv.FormatInt(r.Sort, 10),
			RefCount:  strconv.FormatInt(refCounts[r.Id], 10),
			CreatedAt: convert.TimeToString(r.CreatedAt),
			UpdatedAt: convert.TimeToString(r.UpdatedAt),
		})
	}
	return &types.CategoryPageResp{
		Items: items, Page: strconv.Itoa(page), PageSize: strconv.Itoa(pageSize), Total: strconv.FormatInt(total, 10),
	}, nil
}
