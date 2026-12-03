package testcase

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type TestcaseUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcaseUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcaseUploadLogic {
	return &TestcaseUploadLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *TestcaseUploadLogic) TestcaseUpload(req *types.TestcaseUploadReq) (resp *types.IdResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjTestcaseUpload); err != nil {
		return nil, err
	}
	pid, err := idconvert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	p, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, pid)
	if err != nil || p == nil {
		return nil, errorx.New(404, "题目不存在")
	}
	sort, _ := convert.Int64FromStringDef(req.Sort, 0)
	score, _ := convert.Int64FromStringDef(req.Score, 0)
	row, err := upsertTestcasePair(l.ctx, l.svcCtx, pid, strings.TrimSpace(req.CaseKey), sort, score, []byte(req.Input), []byte(req.Output))
	if err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "上传测例 "+row.CaseKey)
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
