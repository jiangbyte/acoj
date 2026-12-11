// Code scaffolded by goctl. Safe to edit.
package tag

import (
	"context"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagOptionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagOptionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagOptionsLogic {
	return &TagOptionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 题目编辑取用标签下拉：仅需 oj:problem:page。
 */
func (l *TagOptionsLogic) TagOptions() (resp *types.OjTagOptionsResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjProblemPage); err != nil {
		return nil, err
	}
	rows, err := l.svcCtx.OjRepo.ListTags(l.ctx)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjTagOption, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.OjTagOption{Id: convert.FormatID(r.Id), Name: r.Name})
	}
	return &types.OjTagOptionsResp{Items: items}, nil
}
