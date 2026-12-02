package handler

import (
	"net/http"

	file "github.com/jiangbyte/light-gozero/service/system/api/internal/handler/file"
	userhandler "github.com/jiangbyte/light-gozero/service/system/api/internal/handler/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterRawFileHandlers 注册分片 PUT / 公开直链 / 鉴权下载 / 公开头像（非 goctl JSON 路由）。
func RegisterRawFileHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	// 1. 需登录：分片上传与私有下载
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
	// 2. 公开直链与头像读图（无登录）
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/file/public",
				Handler: file.FilePublicHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/user/avatar",
				Handler: userhandler.UserAvatarGetHandler(serverCtx),
			},
		},
		rest.WithPrefix("/api/v1"),
	)
}
