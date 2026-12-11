package problem

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type ProblemDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemDetailLogic {
	return &ProblemDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ProblemDetailLogic) ProblemDetail(req *types.OjProblemDetailReq) (resp *types.OjProblemInfo, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjProblemDetail); err != nil {
		return nil, err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errorx.New(404, "题目不存在")
	}
	tags, _ := l.svcCtx.OjRepo.ListTagNames(l.ctx, id)
	samples, _ := l.svcCtx.OjRepo.ListSamples(l.ctx, id)
	cntMap, _ := l.svcCtx.OjRepo.CountTestcases(l.ctx, []uint64{id})
	var categoryName string
	if row.CategoryId > 0 {
		if names, _ := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, []uint64{row.CategoryId}); names != nil {
			categoryName = names[row.CategoryId]
		}
	}
	info := toProblemInfo(row, tags, samples, cntMap[id], categoryName)
	return &info, nil
}
