package testcase

import (
	"context"
	"fmt"
	"strings"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/storageutil"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
)

/**
 * 将一对 in/out 写入对象存储并 upsert 测例元数据。
 */
func upsertTestcasePair(ctx context.Context, svcCtx *svc.ServiceContext, pid uint64, caseKey string, sort, score int64, inData, outData []byte) (*ojmodel.OjTestcase, error) {
	if len(inData) == 0 || len(outData) == 0 {
		return nil, errorx.New(400, "测例输入输出不能为空")
	}
	caseKey = strings.TrimSpace(caseKey)
	if caseKey == "" {
		existing, _ := svcCtx.OjRepo.ListTestcases(ctx, pid, false)
		caseKey = fmt.Sprintf("%d", len(existing)+1)
	}
	store, err := svcCtx.FileStore.Get(ctx)
	if err != nil {
		return nil, err
	}
	inKey := fmt.Sprintf("oj/testdata/%d/%s.in", pid, caseKey)
	outKey := fmt.Sprintf("oj/testdata/%d/%s.out", pid, caseKey)
	if err := storageutil.PutBytes(ctx, store, inKey, inData, "text/plain"); err != nil {
		return nil, err
	}
	if err := storageutil.PutBytes(ctx, store, outKey, outData, "text/plain"); err != nil {
		return nil, err
	}
	cases, _ := svcCtx.OjRepo.ListTestcases(ctx, pid, false)
	var row *ojmodel.OjTestcase
	for i := range cases {
		if cases[i].CaseKey == caseKey {
			row = &cases[i]
			break
		}
	}
	if row == nil {
		row = &ojmodel.OjTestcase{ProblemId: pid, CaseKey: caseKey}
	}
	row.Sort = sort
	row.Score = score
	row.Enabled = 1
	row.InputObjectKey = inKey
	row.OutputObjectKey = outKey
	row.InputSize = uint64(len(inData))
	row.OutputSize = uint64(len(outData))
	row.InputSha256 = storageutil.SHA256Hex(inData)
	row.OutputSha256 = storageutil.SHA256Hex(outData)
	if row.Id == 0 {
		if err := svcCtx.OjRepo.CreateTestcase(ctx, row); err != nil {
			return nil, err
		}
	} else if err := svcCtx.OjRepo.SaveTestcase(ctx, row); err != nil {
		return nil, err
	}
	_ = svcCtx.OjRepo.BumpSyncVersion(ctx, pid)
	return row, nil
}
