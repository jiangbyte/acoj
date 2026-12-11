package avatar

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

type UserAvatarGetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserAvatarGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserAvatarGetLogic {
	return &UserAvatarGetLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// UserAvatarGet 按用户 ID 取管理端头像对象；仅 biz_type=avatar 的安全图片，返回对象流、元信息与内容类型。
func (l *UserAvatarGetLogic) UserAvatarGet(rawId string) (io.ReadCloser, storage.ObjectInfo, string, error) {
	uid, err := idconvert.ParseID(strings.TrimSpace(rawId))
	if err != nil || uid == 0 {
		return nil, storage.ObjectInfo{}, "", errorx.New(400, "id 无效")
	}
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, uid)
	if err != nil || strings.TrimSpace(user.Avatar) == "" {
		return nil, storage.ObjectInfo{}, "", errorx.New(404, "头像不存在")
	}
	objectKey, nErr := storage.NormalizeKey(strings.TrimSpace(user.Avatar))
	if nErr != nil || !strings.HasPrefix(objectKey, "sys/") {
		return nil, storage.ObjectInfo{}, "", errorx.New(404, "头像不存在")
	}

	// 元数据必须存在且为 avatar 图片，阻断把任意文件挂到 avatar 字段后公开读出
	meta, mErr := l.svcCtx.Repo.SysFile.FindByObjectKey(l.ctx, objectKey)
	if mErr != nil {
		if errors.Is(mErr, gorm.ErrRecordNotFound) {
			return nil, storage.ObjectInfo{}, "", errorx.New(404, "头像不存在")
		}
		return nil, storage.ObjectInfo{}, "", mErr
	}
	if meta.BizType != "avatar" {
		return nil, storage.ObjectInfo{}, "", errorx.New(404, "头像不存在")
	}
	contentType, cErr := storage.ResolveAvatarContentType(meta.ContentType, meta.OriginalName)
	if cErr != nil {
		return nil, storage.ObjectInfo{}, "", cErr
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, storage.ObjectInfo{}, "", errorx.New(500, "存储不可用")
	}
	rc, info, oErr := store.Open(l.ctx, objectKey)
	if oErr != nil {
		return nil, storage.ObjectInfo{}, "", storage.MapError(oErr)
	}
	return rc, info, contentType, nil
}
