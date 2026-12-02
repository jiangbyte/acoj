package file

import (
	"context"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/model/bizfile"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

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

	// 2. 生成 object_key
	original := strings.TrimSpace(req.OriginalName)
	objectKey, err := buildObjectKey(uid, original)
	if err != nil {
		return nil, err
	}
	safeName, _ := sanitizeOriginalName(original)
	contentType := strings.TrimSpace(req.ContentType)
	bizType := strings.TrimSpace(req.BizType)
	var bizID uint64
	if req.BizId != "" {
		bizID, err = idconvert.ParseID(req.BizId)
		if err != nil {
			return nil, errorx.New(400, "biz_id 无效")
		}
	}

	// 3. Initiate + 写会话
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	uploadID, err := store.Initiate(l.ctx, objectKey, storage.InitiateOpts{ContentType: contentType})
	if err != nil {
		return nil, MapStorageErr(err)
	}
	sess := &bizfile.BizFileUpload{
		UploadId:     uploadID,
		ObjectKey:    objectKey,
		OriginalName: safeName,
		ContentType:  contentType,
		BizType:      bizType,
		BizId:        bizID,
		Status:       bizfile.UploadStatusUploading,
		ExpireAt:     uploadExpireAt(l.ctx, l.svcCtx.AppConfig),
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
		ChunkSize:  strconv.FormatInt(store.ChunkSize(), 10),
		MaxParts:   strconv.Itoa(store.MaxParts()),
		UploadVia:  "part_url",
		PublicUrl:  assemblePublicURL(store, objectKey),
	}, nil
}
