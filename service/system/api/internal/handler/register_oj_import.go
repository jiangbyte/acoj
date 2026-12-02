package handler

import (
	"net/http"

	ojhandler "github.com/jiangbyte/acoj/service/system/api/internal/handler/oj"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterOjImportHandlers 注册题目导入 / 测例 zip 等 multipart 路由。
func RegisterOjImportHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{serverCtx.Auth, serverCtx.OperLog},
			[]rest.Route{
				{
					Method:  http.MethodPost,
					Path:    "/oj/problem/import",
					Handler: ojhandler.ProblemImportHandler(serverCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/oj/testcase/upload-zip",
					Handler: ojhandler.TestcaseZipUploadHandler(serverCtx),
				},
			}...,
		),
		rest.WithPrefix("/api/v1"),
	)
}
