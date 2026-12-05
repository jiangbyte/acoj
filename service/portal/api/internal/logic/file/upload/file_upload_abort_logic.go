package upload

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileUploadAbortLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadAbortLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadAbortLogic {
	return &FileUploadAbortLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *FileUploadAbortLogic) FileUploadAbort(req *types.FileUploadAbortReq) error {
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if req.ObjectKey == "" || req.UploadId == "" {
		return errorx.New(400, "object_key 与 upload_id 不能为空")
	}
	sess, err := l.svcCtx.BizFile.FindUploadByUploadId(l.ctx, req.UploadId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "上传会话不存在")
		}
		return err
	}
	if sess.CreatedBy != uid || sess.ObjectKey != req.ObjectKey {
		return errorx.New(403, "无权操作该上传会话")
	}
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return errorx.New(500, "存储不可用")
	}
	if err := store.Abort(l.ctx, req.ObjectKey, req.UploadId); err != nil {
		return storage.MapError(err)
	}
	_ = l.svcCtx.BizFile.UpdateUploadStatus(l.ctx, req.UploadId, bizfile.UploadStatusAborted)
	operlog.SetSummary(l.ctx, "中止文件上传 "+sess.OriginalName)
	return nil
}
