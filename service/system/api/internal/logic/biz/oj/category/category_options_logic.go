// Code scaffolded by goctl. Safe to edit.
package category

import (
	"context"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CategoryOptionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCategoryOptionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CategoryOptionsLogic {
	return &CategoryOptionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 题目编辑取用分类下拉：仅需 oj:problem:page。
 */
func (l *CategoryOptionsLogic) CategoryOptions() (resp *types.OjCategoryOptionsResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjProblemPage); err != nil {
		return nil, err
	}
	rows, err := l.svcCtx.OjRepo.ListCategories(l.ctx)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjCategoryOption, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.OjCategoryOption{Id: convert.FormatID(r.Id), Name: r.Name})
	}
	return &types.OjCategoryOptionsResp{Items: items}, nil
}
