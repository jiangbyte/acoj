package file

import (
	"context"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FileUploadInitLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadInitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadInitLogic {
	return &FileUploadInitLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileUploadInit 创建分片上传会话并落库会话元数据；object_key 由服务端生成。
func (l *FileUploadInitLogic) FileUploadInit(req *types.FileUploadInitReq) (resp *types.FileUploadInitResp, err error) {
	// 1. 权限与操作人
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileUpload); err != nil {
		return nil, err
	}
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "未登录")
	}

	// 2. 清洗文件名并生成 object_key
	original := strings.TrimSpace(req.OriginalName)
	objectKey, err := buildObjectKey("sys", uid, original)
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

	// 3. 取 Store 并 Initiate
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	uploadID, err := store.Initiate(l.ctx, objectKey, storage.InitiateOpts{ContentType: contentType})
	if err != nil {
		return nil, MapStorageErr(err)
	}

	// 4. 写入上传会话（绑定所有者）
	sess := &sysfile.SysFileUpload{
		UploadId:     uploadID,
		ObjectKey:    objectKey,
		OriginalName: safeName,
		ContentType:  contentType,
		BizType:      bizType,
		BizId:        bizID,
		Status:       sysfile.UploadStatusUploading,
		ExpireAt:     uploadExpireAt(l.ctx, l.svcCtx.AppConfig),
		CreatedBy:    uid,
	}
	if err := l.svcCtx.Repo.SysFile.CreateUpload(l.ctx, sess); err != nil {
		_ = store.Abort(l.ctx, objectKey, uploadID)
		return nil, err
	}

	// 5. 组装响应
	operlog.SetSummary(l.ctx, "初始化文件上传 "+safeName)
	resp = &types.FileUploadInitResp{
		UploadId:   uploadID,
		ObjectKey:  objectKey,
		Provider:   store.Provider(),
		AccessMode: store.AccessMode(),
		ChunkSize:  strconv.FormatInt(store.ChunkSize(), 10),
		MaxParts:   strconv.Itoa(store.MaxParts()),
		UploadVia:  "part_url",
		PublicUrl:  assemblePublicURL(store, objectKey),
	}
	return resp, nil
}
