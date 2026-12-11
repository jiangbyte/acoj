package testcase

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type TestcaseDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcaseDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcaseDeleteLogic {
	return &TestcaseDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *TestcaseDeleteLogic) TestcaseDelete(req *types.OjTestcaseDeleteReq) error {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjTestcaseDelete); err != nil {
		return err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "测例 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindTestcase(l.ctx, id)
	if err != nil || row == nil {
		return errorx.New(404, "测例不存在")
	}
	if err := l.svcCtx.OjRepo.DeleteTestcase(l.ctx, id); err != nil {
		return err
	}
	_ = l.svcCtx.OjRepo.BumpSyncVersion(l.ctx, row.ProblemId)
	audit.SetSummary(l.ctx, "删除测例 "+row.CaseKey)
	return nil
}
