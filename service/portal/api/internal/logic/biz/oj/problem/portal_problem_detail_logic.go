package problem

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalProblemDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalProblemDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalProblemDetailLogic {
	return &PortalProblemDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户题目详情：公开题库仅公开已发布；带 contest_id 时校验报名与组题后可读私有赛题。
 */
func (l *PortalProblemDetailLogic) PortalProblemDetail(req *types.PortalProblemDetailReq) (resp *types.PortalProblemInfo, err error) {
	// 1. 加载题目
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, id)
	if err != nil || row == nil {
		return nil, errorx.New(404, "题目不存在")
	}

	// 2. 访问控制：竞赛场景 vs 公开题库
	if strings.TrimSpace(req.ContestId) != "" {
		if err := l.requireContestProblemAccess(req.ContestId, id); err != nil {
			return nil, err
		}
	} else if row.Status != ojmodel.ProblemStatusPublished || row.Visibility != ojmodel.ProblemVisibilityPublic {
		return nil, errorx.New(404, "题目不存在")
	}

	// 3. 组装详情
	tags, _ := l.svcCtx.OjRepo.ListTagNames(l.ctx, id)
	samples, _ := l.svcCtx.OjRepo.ListSamples(l.ctx, id)
	var categoryName string
	if row.CategoryId > 0 {
		if names, _ := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, []uint64{row.CategoryId}); names != nil {
			categoryName = names[row.CategoryId]
		}
	}
	info := toPortalProblem(row, tags, samples, categoryName)
	return &info, nil
}

/**
 * 竞赛读题：竞赛可见、已报名、题目已组入本赛。
 */
func (l *PortalProblemDetailLogic) requireContestProblemAccess(contestIdRaw string, problemId uint64) error {
	cid, err := idconvert.ParseID(contestIdRaw)
	if err != nil || cid == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return errorx.New(404, "竞赛不存在")
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	reg, e := l.svcCtx.OjRepo.FindContestRegistration(l.ctx, cid, uid)
	if e != nil {
		return e
	}
	if reg == nil {
		// 私有赛不露门禁信息；公开赛提示报名
		if c.Visibility == ojmodel.ContestVisibilityPrivate {
			return errorx.New(404, "竞赛不存在")
		}
		return errorx.New(403, "请先报名竞赛")
	}
	cp, err := l.svcCtx.OjRepo.FindContestProblem(l.ctx, cid, problemId)
	if err != nil {
		return err
	}
	if cp == nil {
		return errorx.New(404, "题目不存在")
	}
	return nil
}
