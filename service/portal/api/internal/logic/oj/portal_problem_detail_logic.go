package oj

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalProblemDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalProblemDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalProblemDetailLogic {
	return &PortalProblemDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PortalProblemDetailLogic) PortalProblemDetail(req *types.PortalProblemDetailReq) (resp *types.PortalProblemInfo, err error) {
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, id)
	if err != nil || row == nil || row.Status != ojmodel.ProblemStatusPublished {
		return nil, errorx.New(404, "题目不存在")
	}
	tags, _ := l.svcCtx.OjRepo.ListTagNames(l.ctx, id)
	samples, _ := l.svcCtx.OjRepo.ListSamples(l.ctx, id)
	var categoryName string
	if row.CategoryId > 0 {
		if names, _ := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, []uint64{row.CategoryId}); names != nil {
			categoryName = names[row.CategoryId]
		}
	}
	info := toPortalProblem(row, tags, samples, categoryName)
	return &info, nil
}
