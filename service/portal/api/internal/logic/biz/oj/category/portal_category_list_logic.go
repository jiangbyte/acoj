// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package category

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalCategoryListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalCategoryListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalCategoryListLogic {
	return &PortalCategoryListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 门户分类下拉：全量按 sort 返回。
 */
func (l *PortalCategoryListLogic) PortalCategoryList() (resp *types.OjCategoryListResp, err error) {
	rows, err := l.svcCtx.OjRepo.ListCategories(l.ctx)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjCategoryItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.OjCategoryItem{
			Id:   convert.FormatID(r.Id),
			Name: r.Name,
			Sort: strconv.FormatInt(r.Sort, 10),
		})
	}
	return &types.OjCategoryListResp{Items: items}, nil
}
