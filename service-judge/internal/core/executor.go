package core

import (
	"fmt"
	"os/exec"
	model2 "service-judge/internal/database/model"
	"service-judge/internal/utils"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// ExecutorManager 执行器管理器
type ExecutorManager struct {
	executors sync.Pool
}

var executorManager = &ExecutorManager{
	executors: sync.Pool{
		New: func() interface{} {
			return &SandboxExecutor{}
		},
	},
}

func GetExecutor() *SandboxExecutor {
	return executorManager.executors.Get().(*SandboxExecutor)
}

func ReleaseExecutor(executor *SandboxExecutor) {
	executorManager.executors.Put(executor)
}

// Executor 执行器接口
type Executor interface {
	Execute(workspace *Workspace, testCase *model2.DataTestCase) (*model2.DataJudgeCase, error)
}

// SandboxExecutor 沙箱执行器
type SandboxExecutor struct {
	// mu sync.Mutex
}

// Execute 执行测试用例
func (e *SandboxExecutor) Execute(workspace *Workspace, testCase *model2.DataTestCase) (*model2.DataJudgeCase, error) {
	result := e.initResult(workspace, testCase)

	// 建带内存上限的 cgroup。失败就是系统错误，不再退回 /proc 轮询
	group, err := utils.CreateCgroup(workspace.judgeRequest.MaxMemory, workspace.config.Sandbox.MaxPids)
	if err != nil {
		return e.handleError(result, fmt.Sprintf("创建cgroup失败: %v", err), 1, err)
	}
	defer group.Close()

	return e.executeCommand(workspace, testCase, result, group)
}

// initResult 初始化结果对象
func (e *SandboxExecutor) initResult(workspace *Workspace, testCase *model2.DataTestCase) *model2.DataJudgeCase {
	now := time.Now()
	return &model2.DataJudgeCase{
		ID:             utils.GenerateID(),
		SubmitID:       workspace.judgeRequest.ID,
		CaseSign:       testCase.CaseSign,
		InputData:      testCase.InputData,
		ExpectedOutput: testCase.ExpectedOutput,
		IsSample:       testCase.IsSample,
		Score:          testCase.Score,
		Status:         "PENDING",
		InputFilePath:  "",
		InputFileSize:  0,
		OutputFilePath: "",
		OutputFileSize: 0,
		MaxTime:        0.00,
		MaxMemory:      0.00,
		Message:        "",
		ExitCode:       0,
		Deleted:        false,
		CreateTime:     &now,
		CreateUser:     "0",
		UpdateTime:     &now,
		UpdateUser:     "0",
	}
}

// executeCommand 执行命令并处理结果
func (e *SandboxExecutor) executeCommand(workspace *Workspace, testCase *model2.DataTestCase,
	result *model2.DataJudgeCase, group *utils.Group) (*model2.DataJudgeCase, error) {

	cmd, stdoutBuf, stderrBuf, err := e.prepareCommand(workspace, testCase, group.FD())
	if err != nil {
		return e.handleError(result, fmt.Sprintf("准备命令失败: %v", err), 1, err)
	}

	// 输出超限时杀进程组：启动前挂回调，启动后写入 pgid
	var killPgid atomic.Int32
	killOnTruncate := func() {
		pgid := int(killPgid.Load())
		if pgid > 0 {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
			_ = syscall.Kill(pgid, syscall.SIGKILL)
		}
	}
	stdoutBuf.SetOnTruncate(killOnTruncate)
	stderrBuf.SetOnTruncate(killOnTruncate)

	pgid, procStart, err := e.startAndManageProcess(cmd, group)
	if err != nil {
		return e.handleError(result, fmt.Sprintf("进程管理失败: %v", err), 1, err)
	}
	killPgid.Store(int32(pgid))

	return e.waitForCompletion(cmd, workspace, testCase, result, group, pgid, procStart, stdoutBuf, stderrBuf)
}

const defaultOutputLimitBytes = 2 << 20 // 2 MiB stdout/stderr 上限

// prepareCommand 准备命令执行环境：隔离网络/目录、chdir、限制输出字节。
// 时限从进程真正跑起来才开始计，不在这里用 context 提前扣掉准备时间。
func (e *SandboxExecutor) prepareCommand(workspace *Workspace, testCase *model2.DataTestCase, cgroupFD int) (
	*exec.Cmd, *utils.LimitedWriter, *utils.LimitedWriter, error) {

	runCmd := utils.GetRunCommand(workspace.langConfig, workspace.SourceFile, workspace.BuildFile)
	plan, err := utils.BuildIsolatePlan(runCmd, workspace.RootPath, workspace.RunsPath, workspace.config.Sandbox, cgroupFD)
	if err != nil {
		return nil, nil, nil, err
	}
	cmd := exec.Command(plan.Argv[0], plan.Argv[1:]...)
	cmd.SysProcAttr = plan.Attr
	if plan.Dir != "" {
		cmd.Dir = plan.Dir
	}
	logx.Infof("sandbox mode=%s dir=%s cgroup=v%d fd=%v", plan.Mode, workspace.RunsPath, utils.CgroupVersion(), cgroupFD > 0)

	cmd.Stdin = strings.NewReader(testCase.InputData)
	stdoutBuf := utils.NewLimitedWriter(defaultOutputLimitBytes)
	stderrBuf := utils.NewLimitedWriter(defaultOutputLimitBytes)
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	return cmd, stdoutBuf, stderrBuf, nil
}

// startAndManageProcess 启动进程。v2 用 cgroup fd 在创建时进组；v1 暂停后写入 procs 再恢复。
func (e *SandboxExecutor) startAndManageProcess(cmd *exec.Cmd, group *utils.Group) (int, time.Time, error) {
	if err := cmd.Start(); err != nil {
		return 0, time.Time{}, fmt.Errorf("启动进程失败: %w", err)
	}

	pgid := cmd.Process.Pid
	procStart := time.Now()
	if group.FD() > 0 {
		return pgid, procStart, nil
	}

	// v1 没有 CLONE_INTO_CGROUP，先停住再迁入，避免用户代码先跑出一段没被限制的内存
	if err := syscall.Kill(pgid, syscall.SIGSTOP); err != nil {
		syscall.Kill(-pgid, syscall.SIGKILL)
		_ = cmd.Wait()
		return 0, time.Time{}, fmt.Errorf("暂停进程失败: %w", err)
	}
	if err := group.AddProc(pgid); err != nil {
		syscall.Kill(-pgid, syscall.SIGKILL)
		_ = cmd.Wait()
		return 0, time.Time{}, fmt.Errorf("设置cgroup失败: %w", err)
	}
	if err := syscall.Kill(pgid, syscall.SIGCONT); err != nil {
		syscall.Kill(-pgid, syscall.SIGKILL)
		_ = cmd.Wait()
		return 0, time.Time{}, fmt.Errorf("恢复进程失败: %w", err)
	}
	return pgid, time.Now(), nil
}

// wallClockLimit 墙钟只做安全兜底，给内存回收和等 OOM 留出时间。CPU 限制仍用题目 MaxTime。
func wallClockLimit(cpuLimit time.Duration) time.Duration {
	if cpuLimit <= 0 {
		return 0
	}
	return cpuLimit*3 + time.Second
}

// waitForCompletion 等待命令完成并收集结果。CPU 时限从 procStart 起算；墙钟到点只杀进程组，再按资源证据分类。
func (e *SandboxExecutor) waitForCompletion(cmd *exec.Cmd, workspace *Workspace,
	testCase *model2.DataTestCase, result *model2.DataJudgeCase, group *utils.Group, pgid int, procStart time.Time,
	stdoutBuf, stderrBuf *utils.LimitedWriter) (*model2.DataJudgeCase, error) {

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	limit := time.Duration(workspace.judgeRequest.MaxTime * float64(time.Millisecond))
	stopCPU := group.WatchCPU(limit, pgid)
	defer stopCPU()

	wallLimit := wallClockLimit(limit)
	var timeout <-chan time.Time
	if wallLimit > 0 {
		timer := time.NewTimer(wallLimit)
		defer timer.Stop()
		timeout = timer.C
	}

	var cmdErr error
	wallTimedOut := false
	select {
	case <-timeout:
		wallTimedOut = true
		syscall.Kill(-pgid, syscall.SIGKILL)
		cmdErr = <-done
	case cmdErr = <-done:
	}

	cpu, memBytes, wall := e.collectExecutionMetrics(result, group, procStart)
	result.OutputData = stdoutBuf.String()
	result.Status = e.determineExecutionStatus(workspace, result, group, cpu, memBytes, cmdErr, wallTimedOut, stderrBuf, stdoutBuf, testCase)
	if result.Status == "TIME_LIMIT_EXCEEDED" && wallTimedOut && wall > cpu {
		result.MaxTime = utils.DurationMS(wall)
	}
	if result.Status == "TIME_LIMIT_EXCEEDED" {
		logx.Errorf("TLE - 运行时间: %.2f ms，时间限制: %.2f ms，内存: %.2f KB",
			result.MaxTime, workspace.judgeRequest.MaxTime, result.MaxMemory)
	} else {
		logx.Infof("运行完成 - 状态: %s, 时间: %.2f ms, 内存: %.2f KB, stdout截断=%v stderr截断=%v",
			result.Status, result.MaxTime, result.MaxMemory, stdoutBuf.Truncated(), stderrBuf.Truncated())
	}
	return result, nil
}

// collectExecutionMetrics 用 cgroup 的 CPU 时间和内存峰值填结果。默认上报 CPU 时间。
func (e *SandboxExecutor) collectExecutionMetrics(result *model2.DataJudgeCase, group *utils.Group, procStart time.Time) (time.Duration, uint64, time.Duration) {
	wall := time.Since(procStart)
	cpu, err := group.CPUTime()
	if err != nil {
		logx.Errorf("读取 cgroup CPU 时间失败: %v", err)
	}
	memBytes, memErr := group.MemoryPeak()
	if memErr != nil {
		logx.Errorf("读取 cgroup 内存峰值失败: %v", memErr)
	}
	result.MaxTime = utils.DurationMS(cpu)
	result.MaxMemory = utils.FormatBytesKB(memBytes)
	logx.Infof("cgroup v%d cpu=%.2f ms wall=%.2f ms memory=%.2f KB",
		group.Version, utils.DurationMS(cpu), utils.DurationMS(wall), result.MaxMemory)
	return cpu, memBytes, wall
}

// determineExecutionStatus 判断执行状态。时间和内存都以 cgroup 计数为准。
func (e *SandboxExecutor) determineExecutionStatus(workspace *Workspace, result *model2.DataJudgeCase,
	group *utils.Group, cpu time.Duration, memBytes uint64, cmdErr error, wallTimedOut bool,
	stderrBuf, stdoutBuf *utils.LimitedWriter, testCase *model2.DataTestCase) string {

	limit := time.Duration(workspace.judgeRequest.MaxTime * float64(time.Millisecond))
	limitBytes := utils.MemoryLimitBytesFromKB(workspace.judgeRequest.MaxMemory)

	outcome := classifyExecutionOutcome(executionOutcomeInput{
		OOMKilled:        group.OOMKilled(),
		MemoryLimitHit:   group.MemoryLimitHit(),
		WallTimedOut:     wallTimedOut,
		CPUTime:          cpu,
		MemoryBytes:      memBytes,
		TimeLimit:        limit,
		MemoryLimitBytes: limitBytes,
		CmdErr:           cmdErr,
		Stderr:           stderrBuf.String(),
		StdoutTruncated:  stdoutBuf.Truncated(),
		StderrTruncated:  stderrBuf.Truncated(),
		StdoutWritten:    stdoutBuf.Written(),
		StderrWritten:    stderrBuf.Written(),
		OutputLimitBytes: defaultOutputLimitBytes,
		TestCaseScore:    testCase.Score,
	})

	result.Score = outcome.Score
	result.Message = outcome.Message
	result.ExitCode = outcome.ExitCode
	if outcome.Status == "OUTPUT_LIMIT_EXCEEDED" {
		logx.Infof("OUTPUT_LIMIT_EXCEEDED: %s", result.Message)
	}
	return outcome.Status
}

type executionOutcomeInput struct {
	OOMKilled        bool
	MemoryLimitHit   bool
	WallTimedOut     bool
	CPUTime          time.Duration
	MemoryBytes      uint64
	TimeLimit        time.Duration
	MemoryLimitBytes uint64
	CmdErr           error
	Stderr           string
	StdoutTruncated  bool
	StderrTruncated  bool
	StdoutWritten    int64
	StderrWritten    int64
	OutputLimitBytes int
	TestCaseScore    float64
}

type executionOutcome struct {
	Status   string
	Message  string
	Score    float64
	ExitCode int
}

func memoryLimitExceeded(in executionOutcomeInput) bool {
	if in.OOMKilled {
		return true
	}
	if in.MemoryLimitBytes > 0 && in.MemoryBytes > in.MemoryLimitBytes {
		return true
	}
	// 峰值刚好顶到上限、或 cgroup 记下触顶，只在进程已被杀掉时当作 MLE。
	// 正常跑完的程序可能短暂碰到上限后回收，不能据此误伤。
	abnormal := in.WallTimedOut || in.CmdErr != nil
	if !abnormal {
		return false
	}
	if in.MemoryLimitHit {
		return true
	}
	return in.MemoryLimitBytes > 0 && in.MemoryBytes >= in.MemoryLimitBytes
}

func classifyExecutionOutcome(in executionOutcomeInput) executionOutcome {
	exitCode := exitCodeFromError(in.CmdErr)

	// 1. 内核报了 OOM、峰值超限，或被杀时已触顶 → MLE
	if memoryLimitExceeded(in) {
		return executionOutcome{Status: "MEMORY_LIMIT_EXCEEDED", ExitCode: exitCode}
	}
	// 2. cgroup CPU 时间超过题目时限 → TLE
	if in.TimeLimit > 0 && in.CPUTime > in.TimeLimit {
		return executionOutcome{Status: "TIME_LIMIT_EXCEEDED", ExitCode: exitCode}
	}
	// 3. 墙钟兜底到期：sleep / 阻塞仍算 TLE，避免 SIGKILL 被判成 RE
	if in.WallTimedOut {
		return executionOutcome{Status: "TIME_LIMIT_EXCEEDED", ExitCode: exitCode}
	}

	// 4. 输出超限截断证据
	if in.StdoutTruncated || in.StderrTruncated {
		return executionOutcome{
			Status: "OUTPUT_LIMIT_EXCEEDED",
			Message: fmt.Sprintf("output truncated: stdoutWritten=%d stderrWritten=%d limit=%d",
				in.StdoutWritten, in.StderrWritten, in.OutputLimitBytes),
			ExitCode: exitCode,
		}
	}

	// 5. 非零退出或信号终止 → RE；优先保留 stderr 中的 traceback/异常信息。
	if in.CmdErr != nil {
		message := strings.TrimSpace(in.Stderr)
		if message == "" {
			message = in.CmdErr.Error()
		}
		return executionOutcome{
			Status:   "RUNTIME_ERROR",
			Message:  message,
			ExitCode: exitCode,
		}
	}

	// 正常退出时 stderr 可能是 warning，不据此判 RE。
	return executionOutcome{
		Status: "RUN_SUCCESS",
		Score:  in.TestCaseScore,
	}
}

// executeTestCases 并发执行测试用例
func (w *Workspace) executeTestCases() ([]*model2.DataJudgeCase, error) {
	testCases, err := w.svcCtx.TestCaseRepo().GetTestCasesByProblemIDWithSample(w.ctx, w.judgeRequest.ProblemId, w.judgeRequest.SubmitType)
	if err != nil {
		return nil, fmt.Errorf("获取测试用例失败: %w", err)
	}
	if len(testCases) == 0 {
		return nil, fmt.Errorf("题目没有可执行测试用例")
	}

	results := make([]*model2.DataJudgeCase, 0, len(testCases))
	var wg sync.WaitGroup
	resultChan := make(chan *model2.DataJudgeCase, len(testCases))
	errChan := make(chan error, len(testCases))

	semaphore := make(chan struct{}, 5)

	for _, testCase := range testCases {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(tc model2.DataTestCase) {
			defer wg.Done()
			defer func() { <-semaphore }()

			executor := GetExecutor()
			defer ReleaseExecutor(executor)

			result, err := executor.Execute(w, &tc)
			if err != nil {
				logx.Errorf("执行测试用例 %s 失败: %v", tc.CaseSign, err)
				errChan <- err
				return
			}

			resultChan <- result
		}(testCase)
	}

	wg.Wait()
	close(resultChan)
	close(errChan)

	for result := range resultChan {
		results = append(results, result)
	}

	var firstErr error
	for execErr := range errChan {
		if firstErr == nil {
			firstErr = execErr
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	if len(results) != len(testCases) {
		return nil, fmt.Errorf("执行结果不完整: got=%d want=%d", len(results), len(testCases))
	}

	return results, nil
}

// handleError 统一错误处理
func (e *SandboxExecutor) handleError(result *model2.DataJudgeCase, message string, exitCode int, err error) (*model2.DataJudgeCase, error) {
	result.Status = "SYSTEM_ERROR"
	result.Message = message
	result.ExitCode = exitCode
	logx.Errorf("执行错误: %s, 原始错误: %v", message, err)
	return result, fmt.Errorf("%s: %w", message, err)
}
