package announcement

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestAnnouncementPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestAnnouncementPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestAnnouncementPageLogic {
	return &ContestAnnouncementPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端竞赛公告分页。
 */
func (l *ContestAnnouncementPageLogic) ContestAnnouncementPage(req *types.OjContestAnnouncementPageReq) (*types.OjContestAnnouncementPageResp, error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}
	var statusPtr *int64
	if req.Status != "" {
		st, e := convert.Int64FromString(req.Status)
		if e != nil {
			return nil, errorx.New(400, "状态无效")
		}
		statusPtr = &st
	}

	// 2. 查询组装
	rows, total, err := l.svcCtx.OjRepo.PageContestAnnouncements(l.ctx, cid, page, pageSize, statusPtr)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjContestAnnouncementItem, 0, len(rows))
	for _, r := range rows {
		it := types.OjContestAnnouncementItem{
			Id:        convert.FormatID(r.Id),
			ContestId: convert.FormatID(r.ContestId),
			Title:     r.Title,
			Content:   r.Content,
			Status:    strconv.FormatInt(r.Status, 10),
			CreatedAt: convert.TimeToString(r.CreatedAt),
			UpdatedAt: convert.TimeToString(r.UpdatedAt),
		}
		if r.PublishAt != nil {
			it.PublishAt = convert.TimeToString(*r.PublishAt)
		}
		items = append(items, it)
	}
	return &types.OjContestAnnouncementPageResp{
		Records: items,
		Current: int64(page),
		Size:    int64(pageSize),
		Pages:   paging.Pages(int64(total), pageSize),
		Total:   total,
	}, nil
}
