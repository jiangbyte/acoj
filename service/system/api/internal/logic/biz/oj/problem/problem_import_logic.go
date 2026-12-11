// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package problem

import (
	"context"

	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProblemImportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemImportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemImportLogic {
	return &ProblemImportLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProblemImportLogic) ProblemImport() (resp *types.OjProblemImportResp, err error) {
	// todo: add your logic here and delete this line

	return
}
