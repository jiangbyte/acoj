package registration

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

type ContestRegistrationPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestRegistrationPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestRegistrationPageLogic {
	return &ContestRegistrationPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 竞赛报名分页。
 */
func (l *ContestRegistrationPageLogic) ContestRegistrationPage(req *types.OjContestRegistrationPageReq) (*types.OjContestRegistrationPageResp, error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestRegistration); err != nil {
		return nil, err
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	page, pageSize, err := paging.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}

	// 2. 报名记录
	rows, total, err := l.svcCtx.OjRepo.PageContestRegistrations(l.ctx, cid, page, pageSize)
	if err != nil {
		return nil, err
	}
	uids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		uids = append(uids, r.UserId)
	}
	users, err := l.svcCtx.Repo.BizUser.ListByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}
	umap := make(map[uint64]struct{ Username, Nickname string }, len(users))
	for _, u := range users {
		umap[u.Id] = struct{ Username, Nickname string }{u.Username, u.Nickname}
	}

	// 3. 组装
	items := make([]types.OjContestRegistrationItem, 0, len(rows))
	for _, r := range rows {
		it := types.OjContestRegistrationItem{
			Id:        convert.FormatID(r.Id),
			UserId:    convert.FormatID(r.UserId),
			CreatedAt: convert.TimeToString(r.CreatedAt),
		}
		if u, ok := umap[r.UserId]; ok {
			it.Username = u.Username
			it.Nickname = u.Nickname
		}
		items = append(items, it)
	}
	return &types.OjContestRegistrationPageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
