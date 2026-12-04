package contest

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strings"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestCreateLogic {
	return &ContestCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 创建竞赛草稿。
 */
func (l *ContestCreateLogic) ContestCreate(req *types.ContestCreateReq) (resp *types.IdResp, err error) {
	// 1. 权限与基础字段
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestCreate); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errorx.New(400, "标题不能为空")
	}
	startAt, err := parseContestTime(req.StartAt)
	if err != nil {
		return nil, errorx.New(400, "开始时间无效")
	}
	endAt, err := parseContestTime(req.EndAt)
	if err != nil || !endAt.After(startAt) {
		return nil, errorx.New(400, "结束时间必须晚于开始时间")
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	regType, _ := convert.Int64FromStringDef(req.RegisterType, 0)
	visibility, _ := convert.Int64FromStringDef(req.Visibility, 0)
	if visibility != ojmodel.ContestVisibilityPrivate {
		visibility = ojmodel.ContestVisibilityPublic
	}
	freeze, _ := convert.Int64FromStringDef(req.FreezeMinutes, 0)
	penalty, _ := convert.Int64FromStringDef(req.PenaltyMinutes, 20)
	if penalty < 0 {
		penalty = 0
	}
	portalShowRank := normalizePortalShowFlag(req.PortalShowRank, 1)
	portalShowSubmission := normalizePortalShowFlag(req.PortalShowSubmission, 1)

	// 2. 落库草稿
	row := &ojmodel.Contest{
		Title:                title,
		Mode:                 normalizeContestMode(req.Mode),
		Description:          req.Description,
		StartAt:              startAt,
		EndAt:                endAt,
		RegisterType:         regType,
		RegisterPassword:     strings.TrimSpace(req.RegisterPassword),
		Visibility:           visibility,
		FreezeMinutes:        freeze,
		PenaltyMinutes:       penalty,
		OiScorePolicy:        normalizeOiPolicy(req.OiScorePolicy),
		PortalShowRank:       portalShowRank,
		PortalShowSubmission: portalShowSubmission,
		Status:               ojmodel.ContestStatusDraft,
		CreatedBy:            uid,
		UpdatedBy:            uid,
	}
	if err := l.svcCtx.OjRepo.CreateContest(l.ctx, row); err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "创建竞赛「"+title+"」")
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
