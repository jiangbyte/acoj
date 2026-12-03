package problem

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalProblemMinePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalProblemMinePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalProblemMinePageLogic {
	return &PortalProblemMinePageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 个人中心「我的题目」：题库正式提交按题去重，标记是否曾 AC。
 */
func (l *PortalProblemMinePageLogic) PortalProblemMinePage(req *types.PortalProblemMinePageReq) (*types.PortalProblemMinePageResp, error) {
	// 1. 登录校验 + 分页
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}

	// 2. 聚合分页
	rows, total, err := l.svcCtx.OjRepo.PageUserAttemptedProblems(l.ctx, uid, page, pageSize)
	if err != nil {
		return nil, err
	}

	// 3. 批量补题号/标题/难度
	pids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		pids = append(pids, r.ProblemId)
	}
	pmap, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, pids)
	if err != nil {
		return nil, err
	}

	items := make([]types.PortalProblemMineItem, 0, len(rows))
	for _, r := range rows {
		p := pmap[r.ProblemId]
		acc := "0"
		if r.Accepted {
			acc = "1"
		}
		items = append(items, types.PortalProblemMineItem{
			ProblemId:  idconvert.FormatID(r.ProblemId),
			ProblemKey: p.ProblemKey,
			Title:      p.Title,
			Difficulty: strconv.FormatInt(p.Difficulty, 10),
			Accepted:   acc,
		})
	}
	return &types.PortalProblemMinePageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
