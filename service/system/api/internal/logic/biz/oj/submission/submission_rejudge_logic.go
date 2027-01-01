package submission

import (
	"context"
	"fmt"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SubmissionRejudgeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmissionRejudgeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmissionRejudgeLogic {
	return &SubmissionRejudgeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端批量重测：重置为 pending，清空分点；正式 AC 会回退 accept_count，避免重复累计。
 */
func (l *SubmissionRejudgeLogic) SubmissionRejudge(req *types.IdsReq) error {
	// 1. 权限与入参
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjSubmissionRejudge); err != nil {
		return err
	}
	rawIDs, err := paging.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(rawIDs) == 0 {
		return errorx.New(400, "请选择提交")
	}

	// 2. 批量重置入队（共享判题队列由 portal worker 认领）
	ids := make([]uint64, 0, len(rawIDs))
	for _, sid := range rawIDs {
		id, e := convert.ParseID(sid)
		if e != nil || id == 0 {
			continue
		}
		ids = append(ids, id)
	}
	ids = paging.UniqueUint64s(ids)
	okN, err := l.svcCtx.OjRepo.ResetSubmissionsForRejudge(l.ctx, ids)
	if err != nil {
		return err
	}
	if okN == 0 {
		return errorx.New(404, "提交不存在")
	}
	audit.SetSummary(l.ctx, fmt.Sprintf("重测提交 %d 条", okN))
	return nil
}
