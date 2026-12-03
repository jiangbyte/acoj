package question

import (
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestQuestionCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestQuestionCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestQuestionCreateLogic {
	return &PortalContestQuestionCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 已报名选手提问：开赛后至赛后可提；草稿赛不可。
 */
func (l *PortalContestQuestionCreateLogic) PortalContestQuestionCreate(req *types.PortalContestQuestionCreateReq) (*types.IdResp, error) {
	// 1. 登录与竞赛
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return nil, errorx.New(404, "竞赛不存在")
	}
	phase := ojmodel.ContestPhase(c, time.Now())
	if phase == "draft" || phase == "upcoming" {
		return nil, errorx.New(400, "竞赛未开始，暂不可提问")
	}
	ok, err := shared.ContestRegistered(l.ctx, l.svcCtx, cid, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errorx.New(403, "请先报名后再提问")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errorx.New(400, "标题不能为空")
	}

	// 2. 落库
	row := &ojmodel.ContestQuestion{
		ContestId:    cid,
		UserId:       uid,
		Title:        title,
		Content:      req.Content,
		ReplyContent: "",
		Status:       ojmodel.QuestionStatusPending,
		IsPublic:     0,
	}
	if err := l.svcCtx.OjRepo.CreateContestQuestion(l.ctx, row); err != nil {
		return nil, err
	}
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
