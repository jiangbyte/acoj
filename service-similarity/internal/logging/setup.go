package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/zeromicro/go-zero/core/logx"
	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	defaultLogDir     = "logs"
	defaultMaxSizeMB  = 100
	defaultMaxAgeDays = 14
	defaultMaxBackups = 20
)

var (
	setupOnce sync.Once
	setupErr  error
	fileLog   *lumberjack.Logger
)

// Setup 同时写控制台和滚动日志文件。LOG_PATH 未设置时写到 ./logs。
func Setup(serviceName string) error {
	setupOnce.Do(func() {
		setupErr = setup(serviceName)
	})
	return setupErr
}

func setup(serviceName string) error {
	dir := strings.TrimSpace(os.Getenv("LOG_PATH"))
	if dir == "" {
		dir = defaultLogDir
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}

	fileLog = &lumberjack.Logger{
		Filename:   filepath.Join(dir, serviceName+".log"),
		MaxSize:    defaultMaxSizeMB,
		MaxAge:     defaultMaxAgeDays,
		MaxBackups: defaultMaxBackups,
		LocalTime:  true,
	}

	logx.MustSetup(logx.LogConf{
		ServiceName: serviceName,
		Mode:        "console",
		Encoding:    "json",
		Level:       "info",
		Stat:        true,
		KeepDays:    defaultMaxAgeDays,
	})
	logx.SetWriter(logx.NewWriter(io.MultiWriter(os.Stdout, fileLog)))
	return nil
}

// Close 刷盘并关闭日志文件。
func Close() error {
	_ = logx.Close()
	if fileLog == nil {
		return nil
	}
	err := fileLog.Close()
	fileLog = nil
	return err
}
