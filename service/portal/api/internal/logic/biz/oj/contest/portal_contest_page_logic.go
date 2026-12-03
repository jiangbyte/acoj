package contest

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

type PortalContestPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestPageLogic {
	return &PortalContestPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户竞赛列表：公开赛全员可见；私有赛仅已报名可见。
 */
func (l *PortalContestPageLogic) PortalContestPage(req *types.PortalContestPageReq) (*types.PortalContestPageResp, error) {
	// 1. 分页
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}
	now := time.Now()
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	rows, total, err := l.svcCtx.OjRepo.PagePublishedContests(l.ctx, page, pageSize, req.Phase, now, uid)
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

	// 2. 当前用户报名标记
	registered, err := l.svcCtx.OjRepo.MapUserRegisteredContestIds(l.ctx, uid, ids)
	if err != nil {
		return nil, err
	}

	items := make([]types.PortalContestItem, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		regFlag := "0"
		if registered[r.Id] {
			regFlag = "1"
		}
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
			Registered:    regFlag,
		})
	}
	return &types.PortalContestPageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
