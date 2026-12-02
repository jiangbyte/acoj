package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jiangbyte/acoj/common/response"
	"github.com/jiangbyte/acoj/service/portal/api/internal/config"
	"github.com/jiangbyte/acoj/service/portal/api/internal/handler"
	"github.com/jiangbyte/acoj/service/portal/api/internal/judge"
	"github.com/jiangbyte/acoj/service/portal/api/internal/middleware"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/portal.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 1. 注册统一响应包络
	response.Setup()

	if c.Oj.TestCaseRoot != "" {
		_ = os.MkdirAll(c.Oj.TestCaseRoot, 0o755)
	}
	if c.Oj.OutputRoot != "" {
		_ = os.MkdirAll(c.Oj.OutputRoot, 0o755)
	}

	server := rest.MustNewServer(c.RestConf, response.RestOptions()...)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	defer ctx.Close()

	// 2. 全路由写入客户端 IP/UA；公开鉴权路由再套周期限流
	server.Use(middleware.ClientMeta(c.TrustProxy))
	if ctx.RateLimit != nil {
		server.Use(ctx.RateLimit)
	}

	handler.RegisterHandlers(server, ctx)
	handler.RegisterRawFileHandlers(server, ctx)

	// 3. 业务侧判题 worker（对接 light-sandbox）
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	if ctx.Sandbox != nil {
		judge.NewWorker(ctx).Start(workerCtx)
		fmt.Println("OJ judge worker started (portal)")
	}

	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		cancelWorker()
		server.Stop()
	}()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
