package handler

import (
	"net/http"

	file "github.com/jiangbyte/light-gozero/service/portal/api/internal/handler/file"
	profilehandler "github.com/jiangbyte/light-gozero/service/portal/api/internal/handler/profile"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterRawFileHandlers 注册分片 PUT / 公开直链 / 鉴权下载 / 公开头像。
func RegisterRawFileHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{serverCtx.Auth},
			[]rest.Route{
				{
					Method:  http.MethodPut,
					Path:    "/file/upload/part",
					Handler: file.FilePutPartHandler(serverCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/file/download",
					Handler: file.FileDownloadHandler(serverCtx),
				},
			}...,
		),
		rest.WithPrefix("/api/v1"),
	)
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/file/public",
				Handler: file.FilePublicHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/profile/avatar",
				Handler: profilehandler.ProfileAvatarGetHandler(serverCtx),
			},
		},
		rest.WithPrefix("/api/v1"),
	)
}
