package judge

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/judgecmp"
	"github.com/jiangbyte/acoj/common/biz/sandbox"
	"github.com/jiangbyte/acoj/common/biz/sandbox/pb"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
)

// Worker 在 portal 业务进程内轮询 pending 提交并调用沙箱判题。
type Worker struct {
	svc *svc.ServiceContext
}

func NewWorker(svcCtx *svc.ServiceContext) *Worker { return &Worker{svc: svcCtx} }

// StartWorker 启动后台判题 worker；沙箱未配置时跳过。
func StartWorker(svcCtx *svc.ServiceContext, workerCtx context.Context) {
	if svcCtx.Sandbox == nil {
		return
	}
	NewWorker(svcCtx).Start(workerCtx)
	fmt.Println("OJ judge worker started (portal)")
}

// Start 后台循环。
func (w *Worker) Start(ctx context.Context) {
	interval := time.Duration(w.svc.Config.Oj.PollIntervalMs) * time.Millisecond
	if interval <= 0 {
		interval = 1500 * time.Millisecond
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := w.tick(ctx); err != nil {
					logx.Errorf("judge tick: %v", err)
				}
			}
		}
	}()
}

func (w *Worker) tick(ctx context.Context) error {
	sub, err := w.svc.OjRepo.ClaimPendingSubmission(ctx)
	if err != nil || sub == nil {
		return err
	}
	return w.judgeOne(ctx, sub)
}

func (w *Worker) judgeOne(ctx context.Context, sub *ojmodel.OjSubmission) error {
	// 1. 校验题目与语言
	p, err := w.svc.OjRepo.FindProblemById(ctx, sub.ProblemId)
	if err != nil || p == nil {
		return w.fail(ctx, sub, "题目不存在")
	}
	steps, artifacts, srcPath, ok := sandbox.LangSteps(sub.Language)
	if !ok {
		return w.fail(ctx, sub, "不支持的语言")
	}

	caseRoot := w.svc.Config.Oj.TestCaseRoot
	if caseRoot == "" {
		caseRoot = "./data/acoj/cases"
	}

	// 2. 准备测例目录：正式=同步对象存储；样例=落盘临时目录
	var testCaseDir string
	var expectedOutDir string
	var cleanup func()
	if sub.SubmitKind == ojmodel.SubmitKindSample {
		samples, err := w.svc.OjRepo.ListSamples(ctx, sub.ProblemId)
		if err != nil {
			return w.fail(ctx, sub, "读取样例失败: "+err.Error())
		}
		if len(samples) == 0 {
			return w.fail(ctx, sub, "题目无样例")
		}
		rel, abs, err := materializeSamples(caseRoot, sub.Id, samples)
		if err != nil {
			return w.fail(ctx, sub, "准备样例测例失败: "+err.Error())
		}
		testCaseDir, expectedOutDir = rel, abs
		cleanup = func() { _ = os.RemoveAll(abs) }
	} else {
		// formal / debug：均跑正式测例目录
		cases, err := w.svc.OjRepo.ListTestcases(ctx, sub.ProblemId, true)
		if err != nil {
			return w.fail(ctx, sub, "读取测例失败: "+err.Error())
		}
		if len(cases) == 0 {
			return w.fail(ctx, sub, "题目无正式测例")
		}
		if err := w.svc.CaseSyncer.SyncProblem(ctx, sub.ProblemId); err != nil {
			return w.fail(ctx, sub, "同步测例失败: "+err.Error())
		}
		testCaseDir = ojmodel.CaseDirRel(sub.ProblemId)
		expectedOutDir = filepath.Join(caseRoot, filepath.FromSlash(testCaseDir))
	}
	if cleanup != nil {
		defer cleanup()
	}

	// 3. 写源码到 FilesRoot（与沙箱容器挂载一致），再调沙箱同步 run（files_dir + test_case_dir）
	if w.svc.Sandbox == nil {
		return w.fail(ctx, sub, "沙箱客户端未配置")
	}
	filesRoot := w.svc.Config.Oj.FilesRoot
	if filesRoot == "" {
		filesRoot = "./data/acoj/files"
	}
	filesDir := ojmodel.SourceDirRel(sub.Id)
	srcAbs := filepath.Join(filesRoot, filepath.FromSlash(filesDir), srcPath)
	if err := os.MkdirAll(filepath.Dir(srcAbs), 0o755); err != nil {
		return w.fail(ctx, sub, "准备源码目录失败: "+err.Error())
	}
	if err := os.WriteFile(srcAbs, []byte(sub.SourceCode), 0o644); err != nil {
		return w.fail(ctx, sub, "写入源码失败: "+err.Error())
	}
	req := &pb.RunRequest{
		Language:    sub.Language,
		FilesDir:    filesDir,
		Steps:       steps,
		Artifacts:   artifacts,
		TestCaseDir: testCaseDir,
		StopOnFail:  true,
		Limits: &pb.Limits{
			CpuMs: p.TimeLimitMs, ClockMs: p.TimeLimitMs*3 + 1000,
			MemoryKb: p.MemoryLimitMb * 1024, OutputKb: p.OutputLimitKb, Proc: 64,
		},
	}
	result, err := w.svc.Sandbox.Run(ctx, req)
	if err != nil {
		return w.fail(ctx, sub, "沙箱调用失败: "+err.Error())
	}

	// 4. 编译失败直接 CE
	if len(result.Steps) > 0 && result.Steps[0].Name == "compile" && result.Steps[0].Status != "Accepted" {
		sub.Status = ojmodel.SubmissionDone
		sub.Verdict = ojmodel.VerdictCE
		sub.JudgeMessage = truncate(result.Steps[0].Stderr+" "+result.Steps[0].Message, 500)
		return w.svc.OjRepo.SaveSubmission(ctx, sub)
	}

	outputRoot := w.svc.Config.Oj.OutputRoot
	if outputRoot == "" {
		outputRoot = "./data/acoj/outputs"
	}

	var caseRows []ojmodel.OjSubmissionCase
	pass, total := 0, 0
	maxTime, maxMem := int64(0), int64(0)
	final := ojmodel.VerdictAC

	// 5. 多测：读 cases.jsonl + stdout，与期望 .out 比对
	if result.CasesFile == "" {
		detail := truncate(strings.TrimSpace(result.Status+" "+result.Message), 500)
		if detail == "" {
			detail = "无状态与错误信息"
		}
		return w.fail(ctx, sub, "沙箱未返回测例结果（CasesFile 为空）: "+detail)
	}
	lines, err := readCasesJSONL(filepath.Join(outputRoot, result.CasesFile))
	if err != nil {
		return w.fail(ctx, sub, "读取测例结果失败: "+err.Error())
	}
	total = len(lines)
	for _, line := range lines {
		v, tm, mm, msg := mapSandboxCase(line, expectedOutDir, outputRoot)
		caseRows = append(caseRows, ojmodel.OjSubmissionCase{
			CaseKey: line.ID, Verdict: v, TimeMs: tm, MemoryKb: mm, Message: msg,
		})
		if tm > maxTime {
			maxTime = tm
		}
		if mm > maxMem {
			maxMem = mm
		}
		if v == ojmodel.VerdictAC {
			pass++
		} else if final == ojmodel.VerdictAC {
			final = v
		}
	}

	// 6. 回写提交与分点；仅正式提交 AC 累加题目通过数
	sub.Status = ojmodel.SubmissionDone
	sub.Verdict = final
	sub.PassCount = int64(pass)
	sub.TotalCount = int64(total)
	sub.TimeMs = maxTime
	sub.MemoryKb = maxMem
	if err := w.svc.OjRepo.SaveSubmission(ctx, sub); err != nil {
		return err
	}
	_ = w.svc.OjRepo.ReplaceSubmissionCases(ctx, sub.Id, caseRows)
	// 仅门户正式提交 AC 计入通过数；debug/sample 不计公开统计
	// 竞赛提交不计入题库公开 AC 统计
	if final == ojmodel.VerdictAC && sub.SubmitKind == ojmodel.SubmitKindFormal && sub.ContestId == 0 {
		_ = w.svc.OjRepo.IncrAcceptCount(ctx, sub.ProblemId)
	}
	return nil
}

func (w *Worker) fail(ctx context.Context, sub *ojmodel.OjSubmission, msg string) error {
	sub.Status = ojmodel.SubmissionDone
	sub.Verdict = ojmodel.VerdictSE
	sub.JudgeMessage = truncate(msg, 500)
	return w.svc.OjRepo.SaveSubmission(ctx, sub)
}

/**
 * 把题面样例写成沙箱可用的临时测例目录（info.json + *.in/*.out）。
 */
func materializeSamples(caseRoot string, submissionId uint64, samples []ojmodel.OjSample) (rel string, abs string, err error) {
	// 1. 按提交隔离目录，避免并发互相覆盖
	rel = ojmodel.SampleCaseDirRel(submissionId)
	abs = filepath.Join(caseRoot, filepath.FromSlash(rel))
	if err := os.RemoveAll(abs); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", "", err
	}

	// 2. 写入样例文件与 info.json
	type infoCase struct {
		ID    string `json:"id"`
		Input string `json:"input"`
	}
	info := struct {
		Cases []infoCase `json:"cases"`
	}{}
	for i, s := range samples {
		key := fmt.Sprintf("sample%d", i+1)
		inName := key + ".in"
		outName := key + ".out"
		if err := os.WriteFile(filepath.Join(abs, inName), []byte(s.InputText), 0o644); err != nil {
			_ = os.RemoveAll(abs)
			return "", "", err
		}
		if err := os.WriteFile(filepath.Join(abs, outName), []byte(s.OutputText), 0o644); err != nil {
			_ = os.RemoveAll(abs)
			return "", "", err
		}
		info.Cases = append(info.Cases, infoCase{ID: key, Input: inName})
	}
	raw, _ := json.MarshalIndent(info, "", "  ")
	if err := os.WriteFile(filepath.Join(abs, "info.json"), raw, 0o644); err != nil {
		_ = os.RemoveAll(abs)
		return "", "", err
	}
	return rel, abs, nil
}

type caseLine struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	TimeMs     int64  `json:"time_ms"`
	MemoryKb   int64  `json:"memory_kb"`
	StdoutFile string `json:"stdout_file"`
	Message    string `json:"message"`
}

func readCasesJSONL(path string) ([]caseLine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []caseLine
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var c caseLine
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, sc.Err()
}

func mapSandboxCase(line caseLine, expectedOutDir string, outputRoot string) (verdict string, timeMs, memKb int64, msg string) {
	timeMs, memKb = line.TimeMs, line.MemoryKb
	if line.Status != "Accepted" {
		return mapExecStatus(line.Status), timeMs, memKb, line.Message
	}
	stdoutPath := filepath.Join(outputRoot, line.StdoutFile)
	got, err := os.ReadFile(stdoutPath)
	if err != nil {
		return ojmodel.VerdictSE, timeMs, memKb, "读取 stdout 失败"
	}
	wantPath := filepath.Join(expectedOutDir, line.ID+".out")
	want, err := os.ReadFile(wantPath)
	if err != nil {
		return ojmodel.VerdictSE, timeMs, memKb, "读取期望输出失败"
	}
	if judgecmp.Equal(string(got), string(want)) {
		return ojmodel.VerdictAC, timeMs, memKb, ""
	}
	return ojmodel.VerdictWA, timeMs, memKb, ""
}

func mapExecStatus(st string) string {
	switch st {
	case "Accepted":
		return ojmodel.VerdictAC
	case "TimeLimitExceeded":
		return ojmodel.VerdictTLE
	case "MemoryLimitExceeded":
		return ojmodel.VerdictMLE
	case "OutputLimitExceeded":
		return ojmodel.VerdictOLE
	case "NonZeroExit", "Signalled", "DangerousSyscall":
		return ojmodel.VerdictRE
	default:
		return ojmodel.VerdictSE
	}
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n]
}
