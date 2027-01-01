package problem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/ojimport"
	"github.com/jiangbyte/acoj/common/biz/oj/storageutil"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
)

// ImportParsed 将解析结果写入库与存储。
func ImportParsed(ctx context.Context, svcCtx *svc.ServiceContext, format string, problems []ojimport.ParsedProblem) (jobID uint64, okCount, failCount int, message string, err error) {
	op, _ := convert.ParseID(reqctx.UserId(ctx))
	job := &ojmodel.OjImportJob{Format: format, Status: 0, CreatedBy: op, DetailJSON: "[]"}
	if err := svcCtx.OjRepo.CreateImportJob(ctx, job); err != nil {
		return 0, 0, 0, "", err
	}
	store, err := svcCtx.FileStore.Get(ctx)
	if err != nil {
		return job.Id, 0, 0, "", err
	}
	details := make([]map[string]any, 0, len(problems))
	for _, p := range problems {
		row := &ojmodel.OjProblem{
			Title: p.Title, StatementFormat: p.StatementFormat,
			Description: p.Description, InputDesc: p.InputDesc, OutputDesc: p.OutputDesc, Hint: p.Hint,
			TimeLimitMs: p.TimeLimitMs, MemoryLimitMb: p.MemoryLimitMb, OutputLimitKb: 16384,
			Difficulty: 1, Source: p.Source, Status: ojmodel.ProblemStatusDraft, SpjMode: "none",
			CreatedBy: op, UpdatedBy: op,
		}
		if err := svcCtx.OjRepo.CreateProblem(ctx, row); err != nil {
			failCount++
			details = append(details, map[string]any{"title": p.Title, "error": err.Error()})
			continue
		}
		row.ProblemKey = autoProblemKey(row.Id)
		_ = svcCtx.OjRepo.SaveProblem(ctx, row)
		samples := make([]ojmodel.OjSample, 0, len(p.Samples))
		for i, s := range p.Samples {
			samples = append(samples, ojmodel.OjSample{InputText: s.Input, OutputText: s.Output, Sort: int64(i)})
		}
		_ = svcCtx.OjRepo.ReplaceSamples(ctx, row.Id, samples)
		testcases := make([]ojmodel.OjTestcase, 0, len(p.Tests))
		for i, t := range p.Tests {
			caseKey := fmt.Sprintf("%d", i+1)
			inKey := fmt.Sprintf("oj/testdata/%d/%s.in", row.Id, caseKey)
			outKey := fmt.Sprintf("oj/testdata/%d/%s.out", row.Id, caseKey)
			inData := []byte(t.Input)
			outData := []byte(t.Output)
			if err := storageutil.PutBytes(ctx, store, inKey, inData, "text/plain"); err != nil {
				failCount++
				details = append(details, map[string]any{"title": p.Title, "error": err.Error()})
				continue
			}
			if err := storageutil.PutBytes(ctx, store, outKey, outData, "text/plain"); err != nil {
				failCount++
				details = append(details, map[string]any{"title": p.Title, "error": err.Error()})
				continue
			}
			testcases = append(testcases, ojmodel.OjTestcase{
				ProblemId: row.Id, CaseKey: caseKey, Sort: int64(i), Enabled: 1,
				InputObjectKey: inKey, OutputObjectKey: outKey,
				InputSize: uint64(len(inData)), OutputSize: uint64(len(outData)),
				InputSha256: storageutil.SHA256Hex(inData), OutputSha256: storageutil.SHA256Hex(outData),
			})
		}
		if err := svcCtx.OjRepo.CreateTestcases(ctx, testcases); err != nil {
			failCount++
			details = append(details, map[string]any{"title": p.Title, "error": err.Error()})
			continue
		}
		_ = svcCtx.OjRepo.BumpSyncVersion(ctx, row.Id)
		_ = svcCtx.CaseSyncer.SyncProblem(ctx, row.Id)
		okCount++
		details = append(details, map[string]any{"title": p.Title, "id": row.Id, "ok": true})
	}
	raw, _ := json.Marshal(details)
	job.DetailJSON = string(raw)
	job.SuccessCount = int64(okCount)
	job.FailCount = int64(failCount)
	if failCount == 0 {
		job.Status = 1
		job.Message = fmt.Sprintf("成功导入 %d 题", okCount)
	} else if okCount == 0 {
		job.Status = 3
		job.Message = "全部失败"
	} else {
		job.Status = 2
		job.Message = fmt.Sprintf("成功 %d / 失败 %d", okCount, failCount)
	}
	_ = svcCtx.OjRepo.SaveImportJob(ctx, job)
	return job.Id, okCount, failCount, job.Message, nil
}

// DetectAndParse 按格式或内容解析。
func DetectAndParse(format string, filename string, data []byte) ([]ojimport.ParsedProblem, string, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" || format == "auto" {
		name := strings.ToLower(filename)
		switch {
		case strings.HasSuffix(name, ".xml"):
			format = "fps"
		case strings.HasSuffix(name, ".zip"):
			format = "hydro"
		default:
			if bytes.Contains(data, []byte("<fps")) || bytes.Contains(data, []byte("<item>")) {
				format = "fps"
			} else {
				format = "hydro"
			}
		}
	}
	switch format {
	case "fps":
		ps, err := ojimport.ParseFPS(bytes.NewReader(data))
		return ps, format, err
	case "hydro":
		ps, err := ojimport.ParseHydroZip(data)
		return ps, format, err
	default:
		return nil, format, fmt.Errorf("不支持的格式: %s", format)
	}
}
