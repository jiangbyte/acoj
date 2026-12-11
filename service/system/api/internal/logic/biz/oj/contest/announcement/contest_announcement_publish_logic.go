package announcement

import (
	"context"
	"time"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestAnnouncementPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestAnnouncementPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestAnnouncementPublishLogic {
	return &ContestAnnouncementPublishLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 发布竞赛公告（幂等：已发布可再触达并刷新 publish_at）。
 */
func (l *ContestAnnouncementPublishLogic) ContestAnnouncementPublish(req *types.OjContestAnnouncementIdReq) error {
	// 1. 权限与公告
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

	// 2. 标记已发布
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	if err := l.svcCtx.OjRepo.PublishContestAnnouncement(l.ctx, id, uid, time.Now()); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "发布竞赛公告「"+row.Title+"」")
	return nil
}
