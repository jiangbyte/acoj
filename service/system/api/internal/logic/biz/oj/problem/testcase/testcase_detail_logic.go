// Code scaffolded by goctl. Safe to edit.
package testcase

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/biz/oj/storageutil"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

const testcaseContentLimit = 2 << 20 // 2MiB

type TestcaseDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcaseDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcaseDetailLogic {
	return &TestcaseDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 读取测例元数据与 in/out 文本（超限截断）。
 */
func (l *TestcaseDetailLogic) TestcaseDetail(req *types.OjTestcaseDetailReq) (resp *types.OjTestcaseDetail, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjTestcasePage); err != nil {
		return nil, err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "测例 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindTestcase(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "测例不存在")
	}
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, err
	}
	inData, err := storageutil.ReadAll(l.ctx, store, row.InputObjectKey)
	if err != nil {
		return nil, errorx.New(500, "读取输入失败")
	}
	outData, err := storageutil.ReadAll(l.ctx, store, row.OutputObjectKey)
	if err != nil {
		return nil, errorx.New(500, "读取输出失败")
	}
	truncated := "0"
	if len(inData) > testcaseContentLimit {
		inData = inData[:testcaseContentLimit]
		truncated = "1"
	}
	if len(outData) > testcaseContentLimit {
		outData = outData[:testcaseContentLimit]
		truncated = "1"
	}
	return &types.OjTestcaseDetail{
		Id: convert.FormatID(row.Id), ProblemId: convert.FormatID(row.ProblemId),
		CaseKey: row.CaseKey, Sort: strconv.FormatInt(row.Sort, 10), Score: strconv.FormatInt(row.Score, 10),
		Enabled: strconv.FormatInt(row.Enabled, 10),
		Input:   string(inData), Output: string(outData), Truncated: truncated,
	}, nil
}
