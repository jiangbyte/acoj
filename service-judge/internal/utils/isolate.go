package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"service-judge/internal/config"

	"github.com/zeromicro/go-zero/core/logx"
)

const boxRoot = "/box"

var lookPath = exec.LookPath

// IsolatePlan 隔离后的启动参数与 SysProcAttr。
type IsolatePlan struct {
	Argv []string
	Attr *syscall.SysProcAttr
	// Dir 非空时作为 cmd.Dir（非 bwrap 回退路径）。
	Dir  string
	Mode string // bwrap | clone
}

// BuildIsolatePlan 为编译/运行构造隔离启动计划。
// rootPath 为提交工作区根（含 source/build/runs）；workDir 为进程 cwd（通常 runs）。
func BuildIsolatePlan(argv []string, rootPath, workDir string, cfg config.SandboxConfig, cgroupFD int) (*IsolatePlan, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("隔离命令为空")
	}
	rootAbs, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, fmt.Errorf("解析工作区失败: %w", err)
	}
	workAbs, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("解析工作目录失败: %w", err)
	}

	// 仅显式 off 走 clone；on/auto/空均要求 bwrap，缺失则 fail-closed（禁止无目录 jail 回退）
	if !shouldUseBwrap(cfg.UseBwrap) {
		return buildClonePlan(argv, workAbs, cfg, cgroupFD)
	}
	plan, err := buildBwrapPlan(argv, rootAbs, workAbs, cfg, cgroupFD)
	if err != nil {
		return nil, fmt.Errorf("bwrap 隔离必需但不可用: %w", err)
	}
	return plan, nil
}

func shouldUseBwrap(mode string) bool {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case "off", "false", "0", "no":
		return false
	default: // on / auto / 空：默认强制 bwrap
		return true
	}
}

func buildBwrapPlan(argv []string, rootAbs, workAbs string, cfg config.SandboxConfig, cgroupFD int) (*IsolatePlan, error) {
	bwrapPath, err := lookPath("bwrap")
	if err != nil {
		return nil, err
	}
	chdirRel, err := filepath.Rel(rootAbs, workAbs)
	if err != nil || strings.HasPrefix(chdirRel, "..") {
		return nil, fmt.Errorf("工作目录不在工作区内: work=%s root=%s", workAbs, rootAbs)
	}

	rewritten := rewriteArgvPaths(argv, rootAbs, boxRoot)
	extraBinds, sandboxPath, goRoot, javaHome := sandboxToolchain()
	bwrapArgs := []string{
		bwrapPath,
		"--die-with-parent",
		"--new-session",
		"--ro-bind", "/usr", "/usr",
		"--ro-bind-try", "/usr/local", "/usr/local",
		"--ro-bind", "/lib", "/lib",
		"--ro-bind-try", "/lib64", "/lib64",
		"--ro-bind", "/bin", "/bin",
		"--ro-bind-try", "/sbin", "/sbin",
		"--ro-bind-try", "/etc/ld.so.cache", "/etc/ld.so.cache",
		"--ro-bind-try", "/etc/alternatives", "/etc/alternatives",
		"--ro-bind-try", "/etc/java-17-openjdk", "/etc/java-17-openjdk",
		"--ro-bind-try", "/etc/ssl", "/etc/ssl",
		"--ro-bind-try", "/etc/ca-certificates", "/etc/ca-certificates",
		"--dev", "/dev",
		"--proc", "/proc",
		"--tmpfs", "/tmp",
	}
	if len(extraBinds) > 0 {
		bwrapArgs = append(bwrapArgs, "--dir", sandboxToolchainRoot)
	}
	for _, bind := range extraBinds {
		bwrapArgs = append(bwrapArgs, "--ro-bind-try", bind.Src, bind.Dest)
	}
	bwrapArgs = append(bwrapArgs,
		"--bind", rootAbs, boxRoot,
		"--chdir", filepath.Join(boxRoot, chdirRel),
		"--clearenv",
		"--setenv", "PATH", sandboxPath,
		"--setenv", "HOME", boxRoot,
		"--setenv", "LANG", "C.UTF-8",
		"--setenv", "LC_ALL", "C.UTF-8",
		"--setenv", "GOCACHE", "/tmp/go-cache",
		"--setenv", "GOTMPDIR", "/tmp",
		"--setenv", "GOROOT", goRoot,
		// 1. 目录 jail 内再卸掉能力，避免保留宿主 CAP
		"--cap-drop", "ALL",
	)
	if javaHome != "" {
		bwrapArgs = append(bwrapArgs, "--setenv", "JAVA_HOME", javaHome)
	}
	if cfg.DisableNetwork {
		bwrapArgs = append(bwrapArgs, "--unshare-net")
	}
	dropPriv := cfg.DropPrivileges && os.Geteuid() == 0
	if dropPriv {
		// 2. 先以 nobody 身份启动 bwrap（SysProcAttr.Credential），再进 user ns；
		//    禁止 root 下 --uid（会把 ns uid 映回宿主 root，假降权）。
		bwrapArgs = append(bwrapArgs, "--unshare-user")
	}
	bwrapArgs = append(bwrapArgs, "--")
	bwrapArgs = append(bwrapArgs, rewritten...)

	attr := &syscall.SysProcAttr{Setpgid: true}
	attachCgroup(attr, cgroupFD)
	if dropPriv {
		attr.Credential = &syscall.Credential{
			Uid:         cfg.Uid,
			Gid:         cfg.Gid,
			NoSetGroups: true,
		}
	}
	logx.Infof("sandbox isolate=bwrap netOff=%v dropPriv=%v uid=%d root=%s",
		cfg.DisableNetwork, dropPriv, cfg.Uid, rootAbs)
	return &IsolatePlan{Argv: bwrapArgs, Attr: attr, Mode: "bwrap"}, nil
}

func buildClonePlan(argv []string, workAbs string, cfg config.SandboxConfig, cgroupFD int) (*IsolatePlan, error) {
	attr := &syscall.SysProcAttr{Setpgid: true}
	attachCgroup(attr, cgroupFD)
	if cfg.DisableNetwork {
		attr.Cloneflags |= syscall.CLONE_NEWNET
	}
	if cfg.DropPrivileges && os.Geteuid() == 0 {
		attr.Credential = &syscall.Credential{
			Uid:         cfg.Uid,
			Gid:         cfg.Gid,
			NoSetGroups: true,
		}
	}
	logx.Infof("sandbox isolate=clone netOff=%v dropPriv=%v dir=%s", cfg.DisableNetwork, attr.Credential != nil, workAbs)
	return &IsolatePlan{Argv: argv, Attr: attr, Dir: workAbs, Mode: "clone"}, nil
}

func attachCgroup(attr *syscall.SysProcAttr, cgroupFD int) {
	if cgroupFD > 0 {
		attr.UseCgroupFD = true
		attr.CgroupFD = cgroupFD
	}
}

const sandboxToolchainRoot = "/tmp/acoj-tc"

type sandboxBind struct {
	Src  string
	Dest string
}

var toolchainBins = []string{"gcc", "g++", "javac", "java", "go", "python3"}

var defaultSandboxPath = []string{
	"/usr/local/go/bin",
	"/usr/local/sbin",
	"/usr/local/bin",
	"/usr/sbin",
	"/usr/bin",
	"/sbin",
	"/bin",
}

var defaultSandboxRoots = []string{"/usr", "/usr/local", "/lib", "/lib64", "/bin", "/sbin"}

// sandboxToolchain 把 /usr 之外的编译器只读挂到沙箱 /tmp 下，避免暴露宿主 /home。
func sandboxToolchain() (extraBinds []sandboxBind, sandboxPath, goRoot, javaHome string) {
	pathParts := append([]string{}, defaultSandboxPath...)
	seenPath := map[string]struct{}{}
	for _, part := range pathParts {
		seenPath[part] = struct{}{}
	}
	covered := map[string]struct{}{}
	for _, root := range defaultSandboxRoots {
		covered[root] = struct{}{}
	}
	destByPrefix := map[string]string{}
	goRoot = "/usr/local/go"

	for _, tool := range toolchainBins {
		resolved, err := resolveSandboxTool(tool)
		if err != nil {
			continue
		}
		real := resolved
		if linked, linkErr := filepath.EvalSymlinks(resolved); linkErr == nil {
			real = linked
		}
		binDir := filepath.Dir(real)
		prefix := filepath.Dir(binDir)
		visiblePrefix := prefix
		visibleBin := binDir
		if !pathCovered(prefix, covered) {
			dest, ok := destByPrefix[prefix]
			if !ok {
				dest = filepath.Join(sandboxToolchainRoot, fmt.Sprintf("tc%d", len(destByPrefix)))
				destByPrefix[prefix] = dest
				extraBinds = append(extraBinds, sandboxBind{Src: prefix, Dest: dest})
			}
			visiblePrefix = dest
			visibleBin = filepath.Join(dest, "bin")
		}
		if _, ok := seenPath[visibleBin]; !ok {
			pathParts = append([]string{visibleBin}, pathParts...)
			seenPath[visibleBin] = struct{}{}
		}
		switch tool {
		case "go":
			goRoot = visiblePrefix
		case "java", "javac":
			if javaHome == "" {
				javaHome = visiblePrefix
			}
		}
	}
	return extraBinds, strings.Join(pathParts, ":"), goRoot, javaHome
}

func resolveSandboxTool(name string) (string, error) {
	for _, candidate := range []string{
		filepath.Join("/usr/bin", name),
		filepath.Join("/bin", name),
		filepath.Join("/usr/local/bin", name),
	} {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return exec.LookPath(name)
}

func pathCovered(path string, bound map[string]struct{}) bool {
	for root := range bound {
		if path == root || strings.HasPrefix(path, root+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

// rewriteArgvPaths 将工作区内的绝对路径改写到 /box 下，系统路径保持不变。
func rewriteArgvPaths(argv []string, rootAbs, box string) []string {
	out := make([]string, len(argv))
	rootPrefix := rootAbs + string(os.PathSeparator)
	for i, part := range argv {
		if part == rootAbs {
			out[i] = box
			continue
		}
		if strings.HasPrefix(part, rootPrefix) {
			rel := strings.TrimPrefix(part, rootPrefix)
			out[i] = filepath.Join(box, rel)
			continue
		}
		out[i] = part
	}
	return out
}
