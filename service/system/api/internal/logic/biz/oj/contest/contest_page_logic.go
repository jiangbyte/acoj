package contest

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"

	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestPageLogic {
	return &ContestPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 竞赛分页列表。
 */
func (l *ContestPageLogic) ContestPage(req *types.OjContestPageReq) (resp *types.OjContestPageResp, err error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}
	var statusPtr *int64
	if req.Status != "" {
		v, e := convert.Int64FromStringDef(req.Status, -1)
		if e != nil || v < 0 {
			return nil, errorx.New(400, "状态无效")
		}
		statusPtr = &v
	}

	// 2. 查列表
	rows, total, err := l.svcCtx.OjRepo.PageContests(l.ctx, page, pageSize, req.Title, req.Mode, statusPtr)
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

	// 3. 组装
	items := make([]types.OjContestInfo, 0, len(rows))
	for i := range rows {
		items = append(items, toContestInfo(&rows[i], pc[rows[i].Id], rc[rows[i].Id], nil))
	}
	return &types.OjContestPageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
