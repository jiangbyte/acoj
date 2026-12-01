package handler

import (
	"net/http"

	audit "github.com/jiangbyte/light-gozero/service/system/api/internal/handler/audit"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterAuditExportHandlers 注册审计 CSV 导出（流式响应，独立于 goctl JSON 路由）。
func RegisterAuditExportHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{serverCtx.Auth, serverCtx.OperLog},
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/audit/login_export",
					Handler: audit.AuditLoginExportHandler(serverCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/audit/oper_export",
					Handler: audit.AuditOperExportHandler(serverCtx),
				},
			}...,
		),
		rest.WithPrefix("/api/v1"),
	)
}
