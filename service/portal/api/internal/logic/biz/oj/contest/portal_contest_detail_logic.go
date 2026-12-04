package contest

import (
	"github.com/jiangbyte/acoj/service/portal/api/internal/logic/biz/oj/contest/shared"
	"context"
	"strconv"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestDetailLogic {
	return &PortalContestDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户竞赛详情：私有未报名 404；公开+密码未报名返回完整简介，need_password=1 仅表报名需密码。
 */
func (l *PortalContestDetailLogic) PortalContestDetail(req *types.PortalContestDetailReq) (*types.PortalContestDetail, error) {
	// 1. 加载已发布竞赛
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, id)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return nil, errorx.New(404, "竞赛不存在")
	}
	if err := shared.RequireContestVisible(l.ctx, l.svcCtx, c); err != nil {
		return nil, err
	}

	now := time.Now()
	phase := ojmodel.ContestPhase(c, now)
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	registered, err := shared.ContestRegistered(l.ctx, l.svcCtx, id, uid)
	if err != nil {
		return nil, err
	}

	// 2. 组题摘要
	cps, err := l.svcCtx.OjRepo.ListContestProblems(l.ctx, id)
	if err != nil {
		return nil, err
	}
	regMap, err := l.svcCtx.OjRepo.CountContestRegistrations(l.ctx, []uint64{id})
	if err != nil {
		return nil, err
	}
	pids := make([]uint64, 0, len(cps))
	for _, cp := range cps {
		pids = append(pids, cp.ProblemId)
	}
	brief, err := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, pids)
	if err != nil {
		return nil, err
	}

	showProblems := registered && (phase == "running" || phase == "ended")
	problems := make([]types.PortalContestProblemItem, 0, len(cps))
	if showProblems {
		for _, cp := range cps {
			it := types.PortalContestProblemItem{
				Id:        idconvert.FormatID(cp.Id),
				ProblemId: idconvert.FormatID(cp.ProblemId),
				Label:     cp.Label,
				Score:     strconv.FormatInt(cp.Score, 10),
			}
			if p, ok := brief[cp.ProblemId]; ok {
				it.ProblemKey = p.ProblemKey
				it.ProblemTitle = p.Title
			}
			problems = append(problems, it)
		}
	} else if phase == "upcoming" || !registered {
		for _, cp := range cps {
			problems = append(problems, types.PortalContestProblemItem{
				Id:    idconvert.FormatID(cp.Id),
				Label: cp.Label,
				Score: strconv.FormatInt(cp.Score, 10),
			})
		}
	}

	regFlag := "0"
	if registered {
		regFlag = "1"
	}
	needPwd := "0"
	if c.RegisterType == ojmodel.ContestRegisterPassword && !registered {
		needPwd = "1"
	}
	return &types.PortalContestDetail{
		Id:                   idconvert.FormatID(c.Id),
		Title:                c.Title,
		Mode:                 c.Mode,
		Description:          c.Description,
		StartAt:              convert.TimeToString(c.StartAt),
		EndAt:                convert.TimeToString(c.EndAt),
		Phase:                phase,
		Visibility:           strconv.FormatInt(c.Visibility, 10),
		RegisterType:         strconv.FormatInt(c.RegisterType, 10),
		NeedPassword:         needPwd,
		FreezeMinutes:        strconv.FormatInt(c.FreezeMinutes, 10),
		PenaltyMinutes:       strconv.FormatInt(c.PenaltyMinutes, 10),
		OiScorePolicy:        c.OiScorePolicy,
		PortalShowRank:       strconv.FormatInt(c.PortalShowRank, 10),
		PortalShowSubmission: strconv.FormatInt(c.PortalShowSubmission, 10),
		Registered:           regFlag,
		ProblemCount:         strconv.Itoa(len(cps)),
		RegisterCount:        strconv.FormatInt(regMap[id], 10),
		Problems:             problems,
	}, nil
}
