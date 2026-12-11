package download

import (
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileDownloadUrlLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileDownloadUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileDownloadUrlLogic {
	return &FileDownloadUrlLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// FileDownloadUrl 仅允许下载本人上传的文件：public 直链 / private 预签名。
func (l *FileDownloadUrlLogic) FileDownloadUrl(req *types.FileDownloadUrlReq) (resp *types.FileDownloadUrlResp, err error) {
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "id 无效")
	}
	row, err := l.svcCtx.BizFile.FindById(l.ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "文件不存在")
		}
		return nil, err
	}
	if row.CreatedBy != uid {
		return nil, errorx.New(403, "无权下载该文件")
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	// 以行级 access_mode 为准：仅 public 行在公开存储下给直链；其余走预签名（私有存储）。
	// 切换存储族到 public 前上传的 private 行不会再返回失效的 /file/public 直链。
	if strings.EqualFold(row.AccessMode, string(storage.AccessPublic)) {
		if u := storage.AssemblePublicURL(store, row.ObjectKey); u != "" {
			return &types.FileDownloadUrlResp{DownloadUrl: u}, nil
		}
	}
	sec := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyStorageS3PresignExpireSeconds, appcfg.DefaultStorageS3PresignExpireSec)
	expire := time.Duration(sec) * time.Second
	u, pErr := store.PresignGet(l.ctx, row.ObjectKey, expire)
	if pErr != nil {
		return nil, storage.MapError(pErr)
	}
	return &types.FileDownloadUrlResp{
		DownloadUrl: u,
		ExpiresAt:   time.Now().UTC().Add(expire).Format(time.RFC3339),
	}, nil
}
