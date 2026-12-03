package upload

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileUploadPartsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadPartsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadPartsLogic {
	return &FileUploadPartsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileUploadParts 列出已上传分片（断点续传）。
func (l *FileUploadPartsLogic) FileUploadParts(req *types.FileUploadPartsReq) (resp *types.FileUploadPartsResp, err error) {
	// 1. 权限与会话归属
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileUpload); err != nil {
		return nil, err
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if req.ObjectKey == "" || req.UploadId == "" {
		return nil, errorx.New(400, "object_key 与 upload_id 不能为空")
	}
	sess, err := l.svcCtx.Repo.SysFile.FindUploadByUploadId(l.ctx, req.UploadId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "上传会话不存在")
		}
		return nil, err
	}
	if sess.CreatedBy != uid || sess.ObjectKey != req.ObjectKey {
		return nil, errorx.New(403, "无权操作该上传会话")
	}
	if sess.Status != sysfile.UploadStatusUploading {
		return nil, errorx.New(409, "上传会话状态不允许此操作")
	}
	if time.Now().After(sess.ExpireAt) {
		return nil, errorx.New(410, "上传会话已过期")
	}

	// 2. ListParts
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	parts, err := store.ListParts(l.ctx, req.ObjectKey, req.UploadId)
	if err != nil {
		return nil, storage.MapError(err)
	}
	items := make([]types.FileUploadPartItem, 0, len(parts))
	for _, p := range parts {
		items = append(items, types.FileUploadPartItem{
			PartNumber: convert.IntToString(p.PartNumber),
			Size:       convert.Int64ToString(p.Size),
			Sha256:     p.SHA256,
		})
	}
	return &types.FileUploadPartsResp{Items: items}, nil
}
