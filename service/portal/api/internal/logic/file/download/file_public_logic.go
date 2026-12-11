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
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
)

type FilePublicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFilePublicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePublicLogic {
	return &FilePublicLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// FilePublic 仅允许公开访问模式下、且元数据登记为 avatar+public 的对象直链，返回对象流与元信息。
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

	meta, mErr := l.svcCtx.BizFile.FindByObjectKey(l.ctx, key)
	if mErr != nil {
		if errors.Is(mErr, gorm.ErrRecordNotFound) {
			return nil, storage.ObjectInfo{}, errorx.New(404, "文件不存在")
		}
		return nil, storage.ObjectInfo{}, mErr
	}
	if !strings.EqualFold(meta.BizType, "avatar") || !strings.EqualFold(meta.AccessMode, string(storage.AccessPublic)) {
		return nil, storage.ObjectInfo{}, errorx.New(403, "文件未公开")
	}

	rc, info, oErr := store.Open(l.ctx, key)
	if oErr != nil {
		return nil, storage.ObjectInfo{}, storage.MapError(oErr)
	}
	return rc, info, nil
}
