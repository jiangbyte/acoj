package testcase

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type TestcaseSyncLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcaseSyncLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcaseSyncLogic {
	return &TestcaseSyncLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *TestcaseSyncLogic) TestcaseSync(req *types.TestcaseSyncReq) error {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjTestcaseSync); err != nil {
		return err
	}
	pid, err := idconvert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return errorx.New(400, "题目 ID 无效")
	}
	if err := l.svcCtx.CaseSyncer.SyncProblem(l.ctx, pid); err != nil {
		return errorx.New(500, "同步测例失败: "+err.Error())
	}
	operlog.SetSummary(l.ctx, "同步测例到沙箱")
	return nil
}
