// Code scaffolded by goctl. Safe to edit.
package testcase

import (
	"context"
	"fmt"
	"github.com/jiangbyte/acoj/common/convert"
	"strings"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/oj/storageutil"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestcaseUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcaseUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcaseUpdateLogic {
	return &TestcaseUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 更新测例元数据；若带 input/output 则覆盖对象存储。
 */
func (l *TestcaseUpdateLogic) TestcaseUpdate(req *types.TestcaseUpdateReq) error {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjTestcaseUpload); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "测例 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindTestcase(l.ctx, id)
	if err != nil || row == nil {
		return errorx.New(404, "测例不存在")
	}
	if v := strings.TrimSpace(req.CaseKey); v != "" {
		row.CaseKey = v
	}
	if strings.TrimSpace(req.Sort) != "" {
		if v, e := convert.Int64FromStringDef(req.Sort, row.Sort); e == nil {
			row.Sort = v
		}
	}
	if strings.TrimSpace(req.Score) != "" {
		if v, e := convert.Int64FromStringDef(req.Score, row.Score); e == nil {
			row.Score = v
		}
	}
	if strings.TrimSpace(req.Enabled) != "" {
		if v, e := convert.Int64FromStringDef(req.Enabled, row.Enabled); e == nil {
			row.Enabled = v
		}
	}

	hasIn := req.Input != ""
	hasOut := req.Output != ""
	if hasIn != hasOut {
		return errorx.New(400, "输入输出需同时提供或同时留空")
	}
	if hasIn {
		inData := []byte(req.Input)
		outData := []byte(req.Output)
		store, err := l.svcCtx.FileStore.Get(l.ctx)
		if err != nil {
			return err
		}
		inKey := row.InputObjectKey
		outKey := row.OutputObjectKey
		if inKey == "" {
			inKey = fmt.Sprintf("oj/testdata/%d/%s.in", row.ProblemId, row.CaseKey)
		}
		if outKey == "" {
			outKey = fmt.Sprintf("oj/testdata/%d/%s.out", row.ProblemId, row.CaseKey)
		}
		if err := storageutil.PutBytes(l.ctx, store, inKey, inData, "text/plain"); err != nil {
			return err
		}
		if err := storageutil.PutBytes(l.ctx, store, outKey, outData, "text/plain"); err != nil {
			return err
		}
		row.InputObjectKey, row.OutputObjectKey = inKey, outKey
		row.InputSize, row.OutputSize = uint64(len(inData)), uint64(len(outData))
		row.InputSha256, row.OutputSha256 = storageutil.SHA256Hex(inData), storageutil.SHA256Hex(outData)
	}
	if err := l.svcCtx.OjRepo.SaveTestcase(l.ctx, row); err != nil {
		return err
	}
	_ = l.svcCtx.OjRepo.BumpSyncVersion(l.ctx, row.ProblemId)
	operlog.SetSummary(l.ctx, "更新测例 "+row.CaseKey)
	return nil
}
