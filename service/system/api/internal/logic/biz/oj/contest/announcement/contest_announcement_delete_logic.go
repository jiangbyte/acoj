package announcement

import (
	"context"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestAnnouncementDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestAnnouncementDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestAnnouncementDeleteLogic {
	return &ContestAnnouncementDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 删除竞赛公告。
 */
func (l *ContestAnnouncementDeleteLogic) ContestAnnouncementDelete(req *types.OjContestAnnouncementIdReq) error {
	// 1. 权限与存在性
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "公告 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindContestAnnouncementById(l.ctx, id)
	if err != nil || row == nil {
		return errorx.New(404, "公告不存在")
	}

	// 2. 删除
	if err := l.svcCtx.OjRepo.DeleteContestAnnouncements(l.ctx, []uint64{id}); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "删除竞赛公告「"+row.Title+"」")
	return nil
}
