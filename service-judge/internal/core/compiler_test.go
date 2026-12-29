package core

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"service-judge/internal/svc"
)

func TestClassifyCompileCompletion(t *testing.T) {
	t.Run("success with warning", func(t *testing.T) {
		success, kind, message, exitCode := classifyCompileCompletion(nil, "warning: unused variable")
		if !success {
			t.Fatal("expected compile success")
		}
		if kind != CompileFailureNone {
			t.Fatalf("kind = %q, want %q", kind, CompileFailureNone)
		}
		if message != "" {
			t.Fatalf("message = %q, want empty", message)
		}
		if exitCode != 0 {
			t.Fatalf("exitCode = %d, want 0", exitCode)
		}
	})

	t.Run("user compilation error", func(t *testing.T) {
		err := commandExitError(t, 7)
		success, kind, message, exitCode := classifyCompileCompletion(err, "main.cpp:1: error: expected ';'")
		if success {
			t.Fatal("expected compile failure")
		}
		if kind != CompileFailureUser {
			t.Fatalf("kind = %q, want %q", kind, CompileFailureUser)
		}
		if exitCode != 7 {
			t.Fatalf("exitCode = %d, want 7", exitCode)
		}
		if !strings.Contains(message, "main.cpp:1") || !strings.Contains(message, "exit status 7") {
			t.Fatalf("message did not preserve compiler diagnostics: %q", message)
		}
	})

	t.Run("compile pids exhaustion is system error", func(t *testing.T) {
		err := commandExitError(t, 1)
		success, kind, _, _ := classifyCompileCompletion(err, "fork/exec /compile: resource temporarily unavailable")
		if success {
			t.Fatal("expected compile failure")
		}
		if kind != CompileFailureSystem {
			t.Fatalf("kind = %q, want %q", kind, CompileFailureSystem)
		}
		if got := compileMaxPids(64); got != 256 {
			t.Fatalf("compileMaxPids(64) = %d, want 256", got)
		}
		if got := compileMaxPids(512); got != 512 {
			t.Fatalf("compileMaxPids(512) = %d, want 512", got)
		}
	})

	t.Run("missing compiler binary is system error", func(t *testing.T) {
		err := commandExitError(t, 1)
		success, kind, message, exitCode := classifyCompileCompletion(err, "bwrap: execvp javac: No such file or directory")
		if success {
			t.Fatal("expected compile failure")
		}
		if kind != CompileFailureSystem {
			t.Fatalf("kind = %q, want %q", kind, CompileFailureSystem)
		}
		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1", exitCode)
		}
		if !strings.Contains(message, "execvp javac") {
			t.Fatalf("message = %q, want missing compiler", message)
		}
	})

	t.Run("compiler system error", func(t *testing.T) {
		err := errors.New("start process failed")
		success, kind, message, exitCode := classifyCompileCompletion(err, "")
		if success {
			t.Fatal("expected compile failure")
		}
		if kind != CompileFailureSystem {
			t.Fatalf("kind = %q, want %q", kind, CompileFailureSystem)
		}
		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1", exitCode)
		}
		if !strings.Contains(message, "start process failed") {
			t.Fatalf("message = %q, want system error", message)
		}
	})
}

func TestFormatCompileTimeoutMessage(t *testing.T) {
	message := formatCompileTimeoutMessage(20*time.Second, "partial compiler output")
	if !strings.Contains(message, "compilation timed out after 20s") {
		t.Fatalf("message = %q, want timeout duration", message)
	}
	if !strings.Contains(message, "partial compiler output") {
		t.Fatalf("message = %q, want stderr", message)
	}
}

func TestCompileFailureStatus(t *testing.T) {
	tests := []struct {
		name string
		in   *CompileResult
		want string
	}{
		{name: "user error", in: &CompileResult{FailureKind: CompileFailureUser}, want: "COMPILATION_ERROR"},
		{name: "timeout", in: &CompileResult{FailureKind: CompileFailureTimeout}, want: "SYSTEM_ERROR"},
		{name: "system error", in: &CompileResult{FailureKind: CompileFailureSystem}, want: "SYSTEM_ERROR"},
		{name: "nil result", in: nil, want: "SYSTEM_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compileFailureStatus(tt.in); got != tt.want {
				t.Fatalf("compileFailureStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAcquireCompileSlotRespectsContext(t *testing.T) {
	slots := make(chan struct{}, 1)
	slots <- struct{}{}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	workspace := &Workspace{
		ctx:    ctx,
		svcCtx: &svc.ServiceContext{CompileSlots: slots},
	}
	if _, err := workspace.acquireCompileSlot(); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("acquireCompileSlot() error = %v, want context deadline exceeded", err)
	}

	<-slots
	workspace.ctx = context.Background()
	release, err := workspace.acquireCompileSlot()
	if err != nil {
		t.Fatalf("acquireCompileSlot() after release: %v", err)
	}
	if len(slots) != 1 {
		t.Fatalf("occupied slots = %d, want 1", len(slots))
	}
	release()
	if len(slots) != 0 {
		t.Fatalf("occupied slots after release = %d, want 0", len(slots))
	}
}

func commandExitError(t *testing.T, code int) error {
	t.Helper()
	cmd := exec.Command("sh", "-c", fmt.Sprintf("exit %d", code))
	err := cmd.Run()
	if err == nil {
		t.Fatalf("command unexpectedly exited 0, want %d", code)
	}
	return err
}
