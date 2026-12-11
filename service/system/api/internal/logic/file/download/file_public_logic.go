package download

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

type FilePublicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFilePublicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePublicLogic {
	return &FilePublicLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// FilePublic 仅允许公开访问模式下、且元数据为 avatar 的安全图片直链，返回对象流与元信息。
// 要求 biz_type=avatar 是为了避免全局 public 模式被放大成"任意已上传文件"的公开直链。
func (l *FilePublicLogic) FilePublic(rawKey string) (io.ReadCloser, storage.ObjectInfo, error) {
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, storage.ObjectInfo{}, errorx.New(500, "存储不可用")
	}
	if store.AccessMode() != storage.AccessPublic {
		return nil, storage.ObjectInfo{}, errorx.New(403, "当前非公开访问模式")
	}
	raw := strings.TrimSpace(rawKey)
	if raw == "" {
		return nil, storage.ObjectInfo{}, errorx.New(400, "key 不能为空")
	}
	key, err := storage.NormalizeKey(raw)
	if err != nil {
		return nil, storage.ObjectInfo{}, errorx.New(400, "key 无效")
	}

	// sys 文件：行级 access_mode=public 即可公开直链（管理端发布公开文件）；
	// biz（门户）文件：仅 avatar 且 public 才放行，避免公开模式放大到任意门户文件。
	accessOK := false
	if meta, sErr := l.svcCtx.Repo.SysFile.FindByObjectKey(l.ctx, key); sErr == nil {
		accessOK = strings.EqualFold(meta.AccessMode, string(storage.AccessPublic))
	} else if !errors.Is(sErr, gorm.ErrRecordNotFound) {
		return nil, storage.ObjectInfo{}, sErr
	} else {
		meta, bErr := l.svcCtx.Repo.BizFile.FindByObjectKey(l.ctx, key)
		if bErr != nil {
			if errors.Is(bErr, gorm.ErrRecordNotFound) {
				return nil, storage.ObjectInfo{}, errorx.New(404, "文件不存在")
			}
			return nil, storage.ObjectInfo{}, bErr
		}
		accessOK = strings.EqualFold(meta.BizType, "avatar") && strings.EqualFold(meta.AccessMode, string(storage.AccessPublic))
	}
	if !accessOK {
		return nil, storage.ObjectInfo{}, errorx.New(403, "文件未公开")
	}

	rc, info, err := store.Open(l.ctx, key)
	if err != nil {
		return nil, storage.ObjectInfo{}, storage.MapError(err)
	}
	return rc, info, nil
}
