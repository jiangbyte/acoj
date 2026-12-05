package upload

import (
	"context"
	"strings"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/storage"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/zeromicro/go-zero/core/logx"
)

type FileUploadInitLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadInitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadInitLogic {
	return &FileUploadInitLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// FileUploadInit 门户用户创建分片上传会话，落 biz_file_upload。
func (l *FileUploadInitLogic) FileUploadInit(req *types.FileUploadInitReq) (resp *types.FileUploadInitResp, err error) {
	// 1. 登录用户
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "未登录")
	}

	// 2. 校验文件类型白名单（头像再收紧为位图）
	original := strings.TrimSpace(req.OriginalName)
	contentType := strings.TrimSpace(req.ContentType)
	bizType := strings.TrimSpace(req.BizType)
	allowedCfg := l.svcCtx.AppConfig.GetString(l.ctx, appcfg.KeyStorageAllowedExtensions, appcfg.DefaultStorageAllowedExtensions)
	if err := storage.ValidateUploadFileType(original, contentType, allowedCfg); err != nil {
		return nil, err
	}
	if strings.EqualFold(bizType, "avatar") {
		if err := storage.ValidateAvatarUpload(original, contentType); err != nil {
			return nil, err
		}
	}

	// 3. 生成 object_key
	objectKey, err := storage.BuildObjectKey("biz", uid, original)
	if err != nil {
		return nil, err
	}
	safeName, _ := storage.SanitizeOriginalName(original)
	var bizID uint64
	if req.BizId != "" {
		bizID, err = idconvert.ParseID(req.BizId)
		if err != nil {
			return nil, errorx.New(400, "biz_id 无效")
		}
	}

	// 4. Initiate + 写会话
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	uploadID, err := store.Initiate(l.ctx, objectKey, storage.InitiateOpts{ContentType: contentType})
	if err != nil {
		return nil, storage.MapError(err)
	}
	sess := &bizfile.BizFileUpload{
		UploadId:     uploadID,
		ObjectKey:    objectKey,
		OriginalName: safeName,
		ContentType:  contentType,
		BizType:      bizType,
		BizId:        bizID,
		Status:       bizfile.UploadStatusUploading,
		ExpireAt:     storage.ExpireAtUTC(l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyStorageUploadExpireSeconds, appcfg.DefaultStorageUploadExpireSeconds), appcfg.DefaultStorageUploadExpireSeconds),
		CreatedBy:    uid,
	}
	if err := l.svcCtx.BizFile.CreateUpload(l.ctx, sess); err != nil {
		_ = store.Abort(l.ctx, objectKey, uploadID)
		return nil, err
	}

	operlog.SetSummary(l.ctx, "初始化文件上传 "+safeName)
	return &types.FileUploadInitResp{
		UploadId:   uploadID,
		ObjectKey:  objectKey,
		Provider:   store.Provider(),
		AccessMode: store.AccessMode(),
		ChunkSize:  convert.Int64ToString(store.ChunkSize()),
		MaxParts:   convert.IntToString(store.MaxParts()),
		UploadVia:  "part_url",
		PublicUrl:  storage.AssemblePublicURL(store, objectKey),
	}, nil
}
