package problem

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type ProblemDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemDeleteLogic {
	return &ProblemDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ProblemDeleteLogic) ProblemDelete(req *types.IdsReq) error {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjProblemDelete); err != nil {
		return err
	}
	ids, err := paging.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errorx.New(400, "请选择题目")
	}
	idInts := make([]uint64, 0, len(ids))
	for _, sid := range ids {
		id, e := convert.ParseID(sid)
		if e != nil || id == 0 {
			continue
		}
		idInts = append(idInts, id)
	}
	idInts = paging.UniqueUint64s(idInts)
	if len(idInts) == 0 {
		return errorx.New(400, "题目 ID 无效")
	}
	if err := l.svcCtx.OjRepo.DeleteProblems(l.ctx, idInts); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "删除题目")
	return nil
}
