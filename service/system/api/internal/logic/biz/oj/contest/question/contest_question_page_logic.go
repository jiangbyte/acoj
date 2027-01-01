package question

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

type ContestQuestionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestQuestionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestQuestionPageLogic {
	return &ContestQuestionPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端竞赛提问分页。
 */
func (l *ContestQuestionPageLogic) ContestQuestionPage(req *types.OjContestQuestionPageReq) (*types.OjContestQuestionPageResp, error) {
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

	// 2. 提问列表 + 批量用户信息
	rows, total, err := l.svcCtx.OjRepo.PageContestQuestions(l.ctx, cid, page, pageSize, statusPtr)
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

	items := make([]types.OjContestQuestionItem, 0, len(rows))
	for _, r := range rows {
		it := types.OjContestQuestionItem{
			Id:           convert.FormatID(r.Id),
			ContestId:    convert.FormatID(r.ContestId),
			UserId:       convert.FormatID(r.UserId),
			Title:        r.Title,
			Content:      r.Content,
			ReplyContent: r.ReplyContent,
			RepliedBy:    convert.FormatID(r.RepliedBy),
			Status:       strconv.FormatInt(r.Status, 10),
			IsPublic:     strconv.FormatInt(r.IsPublic, 10),
			CreatedAt:    convert.TimeToString(r.CreatedAt),
			UpdatedAt:    convert.TimeToString(r.UpdatedAt),
		}
		if u, ok := umap[r.UserId]; ok {
			it.Username = u.Username
			it.Nickname = u.Nickname
		}
		if r.RepliedAt != nil {
			it.RepliedAt = convert.TimeToString(*r.RepliedAt)
		}
		items = append(items, it)
	}
	return &types.OjContestQuestionPageResp{
		Records: items,
		Current: int64(page),
		Size:    int64(pageSize),
		Pages:   paging.Pages(int64(total), pageSize),
		Total:   total,
	}, nil
}
