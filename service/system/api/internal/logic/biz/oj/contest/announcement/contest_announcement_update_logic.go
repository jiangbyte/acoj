package announcement

import (
	"context"
	"strings"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestAnnouncementUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestAnnouncementUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestAnnouncementUpdateLogic {
	return &ContestAnnouncementUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 更新竞赛公告标题/正文。
 */
func (l *ContestAnnouncementUpdateLogic) ContestAnnouncementUpdate(req *types.OjContestAnnouncementUpdateReq) error {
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

	// 2. 组装更新字段（管理端表单通常一次提交标题+正文）
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	updates := map[string]any{"updated_by": uid, "content": req.Content}
	if strings.TrimSpace(req.Title) != "" {
		updates["title"] = strings.TrimSpace(req.Title)
	}
	if err := l.svcCtx.OjRepo.UpdateContestAnnouncement(l.ctx, id, updates); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "更新竞赛公告")
	return nil
}
