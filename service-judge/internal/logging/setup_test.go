package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/core/logx"
)

func TestSetupWritesLogFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOG_PATH", dir)

	if err := Setup("service-judge"); err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	t.Cleanup(func() {
		_ = Close()
	})

	logx.Info("dual-write-probe")

	body, err := os.ReadFile(filepath.Join(dir, "service-judge.log"))
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(body), "dual-write-probe") {
		t.Fatalf("log file missing probe message: %s", body)
	}
}
