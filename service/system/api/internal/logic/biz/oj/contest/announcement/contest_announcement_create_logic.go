package announcement

import (
	"context"
	"strings"

	"github.com/jiangbyte/acoj/common/audit"
	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestAnnouncementCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestAnnouncementCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestAnnouncementCreateLogic {
	return &ContestAnnouncementCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 创建竞赛公告草稿。
 */
func (l *ContestAnnouncementCreateLogic) ContestAnnouncementCreate(req *types.OjContestAnnouncementCreateReq) (*types.IdResp, error) {
	// 1. 权限与竞赛
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errorx.New(400, "标题不能为空")
	}

	// 2. 落库草稿
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	row := &ojmodel.OjContestAnnouncement{
		ContestId: cid,
		Title:     title,
		Content:   req.Content,
		Status:    ojmodel.AnnouncementStatusDraft,
		CreatedBy: uid,
		UpdatedBy: uid,
	}
	if err := l.svcCtx.OjRepo.CreateContestAnnouncement(l.ctx, row); err != nil {
		return nil, err
	}
	audit.SetSummary(l.ctx, "创建竞赛公告「"+title+"」")
	return &types.IdResp{Id: convert.FormatID(row.Id)}, nil
}
