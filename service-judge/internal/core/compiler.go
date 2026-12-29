package core

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"service-judge/internal/utils"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// CompilerManager 编译器管理器，管理编译器实例
type CompilerManager struct {
	compilers sync.Pool
}

var compilerManager = &CompilerManager{
	compilers: sync.Pool{
		New: func() interface{} {
			return &DefaultCompiler{}
		},
	},
}

func GetCompiler() *DefaultCompiler {
	return compilerManager.compilers.Get().(*DefaultCompiler)
}

func ReleaseCompiler(compiler *DefaultCompiler) {
	compilerManager.compilers.Put(compiler)
}

type CompileResult struct {
	Success     bool
	Message     string
	ExitCode    int
	MaxTime     float64
	MaxMemory   float64
	FailureKind CompileFailureKind
}

// CompileFailureKind 区分用户代码编译错误与编译基础设施故障。
type CompileFailureKind string

const (
	CompileFailureNone    CompileFailureKind = ""
	CompileFailureUser    CompileFailureKind = "user_compile_error"
	CompileFailureTimeout CompileFailureKind = "timeout"
	CompileFailureSystem  CompileFailureKind = "system"
)

// ErrCompileTimeout 表示编译器超过配置的墙钟时限。
var ErrCompileTimeout = errors.New("compilation timed out")

type Compiler interface {
	Compile(workspace *Workspace) (*CompileResult, error)
}

type DefaultCompiler struct {
	// mu sync.Mutex
}

func (c *DefaultCompiler) Compile(workspace *Workspace) (*CompileResult, error) {
	result := &CompileResult{FailureKind: CompileFailureNone}

	// 编译不设内存上限，但必须进 cgroup，时间和内存都从内核计数读取。
	// Go 编译标准库会并行拉起 compile/asm，进程数高于运行期 MaxPids。
	group, err := utils.CreateCgroupNoMemory(compileMaxPids(workspace.config.Sandbox.MaxPids))
	if err != nil {
		return c.handleError(result, CompileFailureSystem, fmt.Sprintf("创建cgroup失败: %v", err), 1, err)
	}
	defer group.Close()

	compilerCmd := utils.GetCompileCommand(workspace.langConfig, workspace.SourceFile, workspace.BuildFile)
	plan, planErr := utils.BuildIsolatePlan(compilerCmd, workspace.RootPath, workspace.BuildPath, workspace.config.Sandbox, group.FD())
	if planErr != nil {
		return c.handleError(result, CompileFailureSystem, fmt.Sprintf("构建编译隔离失败: %v", planErr), 1, planErr)
	}
	cmd := exec.Command(plan.Argv[0], plan.Argv[1:]...)
	cmd.SysProcAttr = plan.Attr
	if plan.Dir != "" {
		cmd.Dir = plan.Dir
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return c.handleError(result, CompileFailureSystem, fmt.Sprintf("启动进程失败: %v", err), 1, err)
	}

	pgid := cmd.Process.Pid
	procStart := time.Now()
	if group.FD() <= 0 {
		pgid, err = c.controlProcess(cmd, group)
		if err != nil {
			return c.handleError(result, CompileFailureSystem, err.Error(), exitCodeFromError(err), err)
		}
		procStart = time.Now()
	}

	timeout := workspace.config.Compiler.EffectiveTimeout()
	return c.waitForCompletion(cmd, pgid, group, &stderrBuf, procStart, timeout, result)
}

// 进程控制：暂停、写入 cgroup、恢复。v1 没有 clone 进组的办法时走这里。
func (c *DefaultCompiler) controlProcess(cmd *exec.Cmd, group *utils.Group) (int, error) {
	if err := syscall.Kill(cmd.Process.Pid, syscall.SIGSTOP); err != nil {
		return 0, fmt.Errorf("暂停进程失败: %v", err)
	}

	pgid := cmd.Process.Pid
	if err := group.AddProc(pgid); err != nil {
		syscall.Kill(-pgid, syscall.SIGKILL)
		_ = cmd.Wait()
		return 0, fmt.Errorf("设置cgroup失败: %v", err)
	}

	if err := syscall.Kill(cmd.Process.Pid, syscall.SIGCONT); err != nil {
		syscall.Kill(-pgid, syscall.SIGKILL)
		_ = cmd.Wait()
		return 0, fmt.Errorf("恢复进程失败: %v", err)
	}

	return pgid, nil
}

// 等待命令完成并处理结果。编译时限从进程开始跑起算。
func (c *DefaultCompiler) waitForCompletion(cmd *exec.Cmd, pgid int,
	group *utils.Group, stderrBuf *bytes.Buffer, procStart time.Time, timeout time.Duration,
	result *CompileResult) (*CompileResult, error) {

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-timer.C:
		syscall.Kill(-pgid, syscall.SIGKILL)
		waitErr := <-done
		c.fillCompileMetrics(result, group, procStart)
		stderr := strings.TrimSpace(stderrBuf.String())
		result.Success = false
		result.FailureKind = CompileFailureTimeout
		result.Message = formatCompileTimeoutMessage(timeout, stderr)
		result.ExitCode = exitCodeFromError(waitErr)
		logx.Errorf("编译超时，杀死整个进程组，运行时间: %.2f ms，超时: %s", result.MaxTime, timeout)
		return result, fmt.Errorf("%w after %s", ErrCompileTimeout, timeout)
	case err := <-done:
		return c.handleCompletion(err, group, stderrBuf, procStart, result)
	}
}

// fillCompileMetrics 用进程墙钟和内核内存峰值填写编译消耗。
func (c *DefaultCompiler) fillCompileMetrics(result *CompileResult, group *utils.Group, procStart time.Time) {
	cpu, err := group.CPUTime()
	if err != nil {
		logx.Errorf("读取编译 CPU 时间失败: %v", err)
		cpu = time.Since(procStart)
	}
	mem, memErr := group.MemoryPeak()
	if memErr != nil {
		logx.Errorf("读取编译内存峰值失败: %v", memErr)
	}
	result.MaxTime = utils.DurationMS(cpu)
	result.MaxMemory = utils.FormatBytesKB(mem)
}

// 处理正常完成情况
func (c *DefaultCompiler) handleCompletion(err error, group *utils.Group, stderrBuf *bytes.Buffer,
	procStart time.Time, result *CompileResult) (*CompileResult, error) {

	c.fillCompileMetrics(result, group, procStart)

	stderr := strings.TrimSpace(stderrBuf.String())
	success, kind, message, exitCode := classifyCompileCompletion(err, stderr)
	result.Success = success
	result.FailureKind = kind
	result.Message = message
	result.ExitCode = exitCode

	if !success {
		if message == "" {
			message = "unknown compilation failure"
			result.Message = message
		}
		logx.Errorf("编译失败: %s", message)
		return result, err
	}

	if stderr != "" {
		logx.Infof("编译成功但存在告警: %s", stderr)
	}
	logx.Infof("编译完成, 内存峰值: %.2f KB, 用时 %.2f ms", result.MaxMemory, result.MaxTime)
	return result, nil
}

// classifyCompileCompletion 区分编译成功、用户代码编译失败和编译器系统故障。
// 退出码为 0 时，即使 stderr 有 warning 也视为编译成功。
func classifyCompileCompletion(err error, stderr string) (bool, CompileFailureKind, string, int) {
	stderr = strings.TrimSpace(stderr)
	if err == nil {
		return true, CompileFailureNone, "", 0
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() >= 0 {
		kind := CompileFailureUser
		if isCompileInfrastructureFailure(stderr) {
			kind = CompileFailureSystem
		}
		return false, kind, formatCompileFailureMessage(err, stderr), exitErr.ExitCode()
	}

	return false, CompileFailureSystem, formatCompileFailureMessage(err, stderr), exitCodeFromError(err)
}

func compileMaxPids(configured int) int {
	maxPids := utils.ResolveMaxPids(configured)
	if maxPids < 256 {
		return 256
	}
	return maxPids
}

func isCompileInfrastructureFailure(stderr string) bool {
	lower := strings.ToLower(stderr)
	if strings.Contains(lower, "bwrap: execvp") && strings.Contains(lower, "no such file") {
		return true
	}
	if strings.Contains(lower, "resource temporarily unavailable") {
		return true
	}
	return strings.Contains(lower, "failed to create new os thread")
}

func formatCompileFailureMessage(err error, stderr string) string {
	message := strings.TrimSpace(stderr)
	if err != nil {
		if message == "" {
			message = err.Error()
		} else {
			message = fmt.Sprintf("%v\n\n%s", err, message)
		}
	}
	if strings.TrimSpace(message) == "" {
		return "unknown compilation failure"
	}
	return message
}

func formatCompileTimeoutMessage(timeout time.Duration, stderr string) string {
	message := fmt.Sprintf("compilation timed out after %s", timeout)
	if stderr = strings.TrimSpace(stderr); stderr != "" {
		message = fmt.Sprintf("%s\n\n%s", message, stderr)
	}
	return message
}

// 统一错误处理
func (c *DefaultCompiler) handleError(result *CompileResult, kind CompileFailureKind,
	message string, exitCode int, err error) (*CompileResult, error) {
	result.Success = false
	result.FailureKind = kind
	result.Message = message
	result.ExitCode = exitCode
	logx.Errorf("%s", message)
	return result, err
}

func exitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}

func (w *Workspace) compile() (*CompileResult, error) {
	compiler := &DefaultCompiler{}
	return compiler.Compile(w)
}
