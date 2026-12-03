package registration

import (
	"context"
	"strconv"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestMinePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestMinePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestMinePageLogic {
	return &PortalContestMinePageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 个人中心「我的竞赛」：已报名竞赛分页，附阶段与题数。
 */
func (l *PortalContestMinePageLogic) PortalContestMinePage(req *types.PortalContestMinePageReq) (*types.PortalContestMinePageResp, error) {
	// 1. 登录校验 + 分页
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}

	// 2. 报名分页 + 竞赛批量加载
	rows, total, err := l.svcCtx.OjRepo.PageContestsRegisteredByUser(l.ctx, uid, page, pageSize)
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.Id)
	}
	pc, err := l.svcCtx.OjRepo.CountContestProblems(l.ctx, ids)
	if err != nil {
		return nil, err
	}
	rc, err := l.svcCtx.OjRepo.CountContestRegistrations(l.ctx, ids)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	items := make([]types.PortalContestItem, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		items = append(items, types.PortalContestItem{
			Id:            idconvert.FormatID(r.Id),
			Title:         r.Title,
			Mode:          r.Mode,
			StartAt:       convert.TimeToString(r.StartAt),
			EndAt:         convert.TimeToString(r.EndAt),
			Phase:         ojmodel.ContestPhase(r, now),
			Visibility:    strconv.FormatInt(r.Visibility, 10),
			RegisterType:  strconv.FormatInt(r.RegisterType, 10),
			ProblemCount:  strconv.FormatInt(pc[r.Id], 10),
			RegisterCount: strconv.FormatInt(rc[r.Id], 10),
			Registered:    "1",
		})
	}
	return &types.PortalContestMinePageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
