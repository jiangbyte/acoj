package problem

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/batchutil"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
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
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjProblemDelete); err != nil {
		return err
	}
	ids, err := batchutil.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errorx.New(400, "请选择题目")
	}
	for _, sid := range ids {
		id, err := idconvert.ParseID(sid)
		if err != nil || id == 0 {
			continue
		}
		_ = l.svcCtx.OjRepo.DeleteProblem(l.ctx, id)
	}
	operlog.SetSummary(l.ctx, "删除题目")
	return nil
}
