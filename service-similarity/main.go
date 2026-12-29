package main

import (
	"flag"
	"os"
	"service-similarity/internal/app"
	"service-similarity/internal/logging"

	"github.com/zeromicro/go-zero/core/logx"
)

var (
	configFile = flag.String("f", "etc/similar-local.yaml", "本地配置文件路径（local 可提交；dev 用 etc/similar-dev.yaml）")
	useNacos   = flag.Bool("nacos", false, "是否使用 Nacos 配置中心")
)

func main() {
	flag.Parse()

	if err := logging.Setup("service-similarity"); err != nil {
		_, _ = os.Stderr.WriteString("初始化日志失败: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer func() {
		_ = logging.Close()
	}()

	appManager := app.NewAppManager(*configFile, *useNacos)

	if err := appManager.Run(); err != nil {
		logx.Errorf("应用启动失败: %v", err)
		os.Exit(1)
	}
}
