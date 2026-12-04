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

type ContestUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestUpdateLogic {
	return &ContestUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 更新竞赛元数据。
 */
func (l *ContestUpdateLogic) ContestUpdate(req *types.ContestUpdateReq) error {
	// 1. 权限与加载
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindContestById(l.ctx, id)
	if err != nil || row == nil {
		return errorx.New(404, "竞赛不存在")
	}

	// 2. 覆盖可选字段
	if v := strings.TrimSpace(req.Title); v != "" {
		row.Title = v
	}
	if strings.TrimSpace(req.Mode) != "" {
		row.Mode = normalizeContestMode(req.Mode)
	}
	row.Description = req.Description
	if strings.TrimSpace(req.StartAt) != "" {
		t, e := parseContestTime(req.StartAt)
		if e != nil {
			return errorx.New(400, "开始时间无效")
		}
		row.StartAt = t
	}
	if strings.TrimSpace(req.EndAt) != "" {
		t, e := parseContestTime(req.EndAt)
		if e != nil {
			return errorx.New(400, "结束时间无效")
		}
		row.EndAt = t
	}
	if !row.EndAt.After(row.StartAt) {
		return errorx.New(400, "结束时间必须晚于开始时间")
	}
	if strings.TrimSpace(req.RegisterType) != "" {
		v, _ := convert.Int64FromStringDef(req.RegisterType, row.RegisterType)
		row.RegisterType = v
	}
	row.RegisterPassword = strings.TrimSpace(req.RegisterPassword)
	if strings.TrimSpace(req.Visibility) != "" {
		v, _ := convert.Int64FromStringDef(req.Visibility, row.Visibility)
		if v != ojmodel.ContestVisibilityPrivate {
			v = ojmodel.ContestVisibilityPublic
		}
		row.Visibility = v
	}
	if strings.TrimSpace(req.FreezeMinutes) != "" {
		v, _ := convert.Int64FromStringDef(req.FreezeMinutes, row.FreezeMinutes)
		row.FreezeMinutes = v
	}
	if strings.TrimSpace(req.PenaltyMinutes) != "" {
		v, _ := convert.Int64FromStringDef(req.PenaltyMinutes, row.PenaltyMinutes)
		row.PenaltyMinutes = v
	}
	if strings.TrimSpace(req.OiScorePolicy) != "" {
		row.OiScorePolicy = normalizeOiPolicy(req.OiScorePolicy)
	}
	if strings.TrimSpace(req.PortalShowRank) != "" {
		row.PortalShowRank = normalizePortalShowFlag(req.PortalShowRank, row.PortalShowRank)
	}
	if strings.TrimSpace(req.PortalShowSubmission) != "" {
		row.PortalShowSubmission = normalizePortalShowFlag(req.PortalShowSubmission, row.PortalShowSubmission)
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	row.UpdatedBy = uid

	// 3. 保存
	if err := l.svcCtx.OjRepo.SaveContest(l.ctx, row); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "更新竞赛「"+row.Title+"」")
	return nil
}
