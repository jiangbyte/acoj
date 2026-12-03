package question

import (
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"context"
	"strconv"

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

type PortalContestQuestionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestQuestionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestQuestionPageLogic {
	return &PortalContestQuestionPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户答疑分页：本人提问 + 公开答疑。
 */
func (l *PortalContestQuestionPageLogic) PortalContestQuestionPage(req *types.PortalContestQuestionPageReq) (*types.PortalContestQuestionPageResp, error) {
	// 1. 竞赛可见性与分页参数
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return nil, errorx.New(404, "竞赛不存在")
	}
	if err := shared.RequireContestVisible(l.ctx, l.svcCtx, c); err != nil {
		return nil, err
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	mineOnly := req.MineOnly == "1"
	if mineOnly && uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}

	// 2. DB 分页查询 + 批量昵称
	rows, total, err := l.svcCtx.OjRepo.PagePortalContestQuestions(l.ctx, cid, uid, page, pageSize, mineOnly)
	if err != nil {
		return nil, err
	}
	uids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		uids = append(uids, r.UserId)
	}
	umap, err := l.svcCtx.BizUser.MapPublicBriefByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}

	items := make([]types.PortalContestQuestionItem, 0, len(rows))
	for _, r := range rows {
		mine := "0"
		if uid > 0 && r.UserId == uid {
			mine = "1"
		}
		it := types.PortalContestQuestionItem{
			Id:           idconvert.FormatID(r.Id),
			UserId:       idconvert.FormatID(r.UserId),
			Title:        r.Title,
			Content:      r.Content,
			ReplyContent: r.ReplyContent,
			Status:       strconv.FormatInt(r.Status, 10),
			IsPublic:     strconv.FormatInt(r.IsPublic, 10),
			Mine:         mine,
			CreatedAt:    convert.TimeToString(r.CreatedAt),
		}
		if u, ok := umap[r.UserId]; ok {
			it.Nickname = u.Nickname
		}
		if r.RepliedAt != nil {
			it.RepliedAt = convert.TimeToString(*r.RepliedAt)
		}
		items = append(items, it)
	}
	return &types.PortalContestQuestionPageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.FormatInt(total, 10),
	}, nil
}
