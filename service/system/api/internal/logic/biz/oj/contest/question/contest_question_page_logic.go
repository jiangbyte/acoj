package question

import (
	"context"
	"strconv"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/common/perm"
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
func (l *ContestQuestionPageLogic) ContestQuestionPage(req *types.ContestQuestionPageReq) (*types.ContestQuestionPageResp, error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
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

	items := make([]types.ContestQuestionItem, 0, len(rows))
	for _, r := range rows {
		it := types.ContestQuestionItem{
			Id:           idconvert.FormatID(r.Id),
			ContestId:    idconvert.FormatID(r.ContestId),
			UserId:       idconvert.FormatID(r.UserId),
			Title:        r.Title,
			Content:      r.Content,
			ReplyContent: r.ReplyContent,
			RepliedBy:    idconvert.FormatID(r.RepliedBy),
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
	return &types.ContestQuestionPageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
