package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/contest/similarity"
	"os"
	"os/signal"
	"syscall"

	"github.com/jiangbyte/acoj/common/registry"
	"github.com/jiangbyte/acoj/common/response"
	"github.com/jiangbyte/acoj/common/swaggerui"
	"github.com/jiangbyte/acoj/service/system/api/internal/config"
	"github.com/jiangbyte/acoj/service/system/api/internal/handler"
	"github.com/jiangbyte/acoj/service/system/api/internal/middleware"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

//go:embed docs/swagger.json
var swaggerDoc []byte

var configFile = flag.String("f", "etc/system.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 1. 注册统一响应包络（含业务错误与路由 404/405）
	response.Setup()

	server := rest.MustNewServer(c.RestConf, response.RestOptions()...)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	defer ctx.Close()

	// 2. 全路由写入客户端 IP/UA；公开鉴权路由再套周期限流
	server.Use(middleware.ClientMeta(c.TrustProxy, c.TrustedProxyCIDRs))
	if ctx.RateLimit != nil {
		server.Use(ctx.RateLimit)
	}

	handler.RegisterHandlers(server, ctx)
	// 3. Swagger（默认关；本地 Enabled=true 或 SYSTEM_SWAGGER_ENABLED=true）
	swaggerui.Register(server, c.Swagger.Enabled, swaggerDoc)

	// 4. etcd 自注册（失败只告警，不阻断启动）
	regCtx, cancelReg := context.WithCancel(context.Background())
	defer cancelReg()
	similarity.Start(regCtx, ctx)
	if len(c.Etcd.Endpoints) > 0 && c.Etcd.RegisterPrefix != "" {
		reg := registry.NewRegistrar(registry.RegisterOptions{
			Endpoints:       c.Etcd.Endpoints,
			Prefix:          c.Etcd.RegisterPrefix,
			HTTPAddr:        registry.AdvertiseHTTP(c.Host, c.Port, c.Etcd.AdvertiseHTTP),
			Username:        c.Etcd.Username,
			Password:        c.Etcd.Password,
			LeaseTTLSeconds: c.Etcd.LeaseTTLSeconds,
		})
		go reg.Run(regCtx)
	}

	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		cancelReg()
		server.Stop()
	}()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
