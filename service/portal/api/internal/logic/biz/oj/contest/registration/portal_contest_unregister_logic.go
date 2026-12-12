package registration

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalContestUnregisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestUnregisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestUnregisterLogic {
	return &PortalContestUnregisterLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户取消本人报名：仅允许开赛前操作，避免开赛后破坏参赛与榜单数据。
 */
func (l *PortalContestUnregisterLogic) PortalContestUnregister(req *types.OjContestUnregisterReq) error {
	uid, err := convert.ParseID(reqctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return errorx.New(401, "请先登录")
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}

	contest, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || contest == nil || contest.Status == ojmodel.ContestStatusDraft {
		return errorx.New(404, "竞赛不存在")
	}
	if ojmodel.ContestPhase(contest, time.Now()) != "upcoming" {
		return errorx.New(400, "竞赛已开始，无法取消报名")
	}

	registration, err := l.svcCtx.OjRepo.FindContestRegistration(l.ctx, cid, uid)
	if err != nil {
		return err
	}
	if registration == nil {
		return errorx.New(404, "未报名该竞赛")
	}
	return l.svcCtx.OjRepo.DeleteContestRegistration(l.ctx, cid, uid)
}
