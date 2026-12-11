package download

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
)

type FileDownloadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileDownloadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileDownloadLogic {
	return &FileDownloadLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

type localURLVerifier interface {
	VerifySignedRequest(method, path string, query url.Values, now time.Time) error
}

// FileDownload 校验签名直链后返回对象流与元信息，由 handler 负责写出。
func (l *FileDownloadLogic) FileDownload(method, path string, query url.Values) (io.ReadCloser, storage.ObjectInfo, error) {
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, storage.ObjectInfo{}, errorx.New(500, "存储不可用")
	}
	v, ok := store.(localURLVerifier)
	if !ok {
		return nil, storage.ObjectInfo{}, errorx.New(400, "当前存储不支持签名下载")
	}
	if err := v.VerifySignedRequest(method, path, query, time.Now()); err != nil {
		return nil, storage.ObjectInfo{}, errorx.New(403, "签名无效或已过期")
	}

	raw := strings.TrimSpace(query.Get("key"))
	if raw == "" {
		return nil, storage.ObjectInfo{}, errorx.New(400, "key 不能为空")
	}
	key, nErr := storage.NormalizeKey(raw)
	if nErr != nil {
		return nil, storage.ObjectInfo{}, errorx.New(400, "key 无效")
	}
	if _, mErr := l.svcCtx.BizFile.FindByObjectKey(l.ctx, key); mErr != nil {
		if errors.Is(mErr, gorm.ErrRecordNotFound) {
			return nil, storage.ObjectInfo{}, errorx.New(404, "文件不存在")
		}
		return nil, storage.ObjectInfo{}, mErr
	}

	rc, info, oErr := store.Open(l.ctx, key)
	if oErr != nil {
		return nil, storage.ObjectInfo{}, storage.MapError(oErr)
	}
	return rc, info, nil
}
