package problem

import (
	"github.com/jiangbyte/acoj/common/convert"
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type ProblemUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemUpdateLogic {
	return &ProblemUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ProblemUpdateLogic) ProblemUpdate(req *types.ProblemUpdateReq) error {
	// 1. 权限与定位题目
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjProblemUpdate); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "题目 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, id)
	if err != nil {
		return err
	}
	if row == nil {
		return errorx.New(404, "题目不存在")
	}
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))

	// 2. 按可选字段更新
	if v := strings.TrimSpace(req.ProblemKey); v != "" {
		row.ProblemKey = v
	}
	if v := strings.TrimSpace(req.Title); v != "" {
		row.Title = v
	}
	if v := strings.TrimSpace(req.StatementFormat); v != "" {
		row.StatementFormat = v
	}
	// go-zero optional 无法区分「未传」与「传空」；描述类字段按请求值直接覆盖
	row.Description = req.Description
	row.InputDesc = req.InputDesc
	row.OutputDesc = req.OutputDesc
	row.Hint = req.Hint
	if v, err := convert.Int64FromStringDef(req.TimeLimitMs, row.TimeLimitMs); err == nil && strings.TrimSpace(req.TimeLimitMs) != "" {
		row.TimeLimitMs = v
	}
	if v, err := convert.Int64FromStringDef(req.MemoryLimitMb, row.MemoryLimitMb); err == nil && strings.TrimSpace(req.MemoryLimitMb) != "" {
		row.MemoryLimitMb = v
	}
	if v, err := convert.Int64FromStringDef(req.OutputLimitKb, row.OutputLimitKb); err == nil && strings.TrimSpace(req.OutputLimitKb) != "" {
		row.OutputLimitKb = v
	}
	if v, err := convert.Int64FromStringDef(req.Difficulty, row.Difficulty); err == nil && strings.TrimSpace(req.Difficulty) != "" {
		row.Difficulty = v
	}
	if req.Source != "" || strings.TrimSpace(req.Source) == "" {
		row.Source = strings.TrimSpace(req.Source)
	}
	if strings.TrimSpace(req.CategoryId) != "" {
		cid, err := parseCategoryId(req.CategoryId)
		if err != nil {
			return errorx.New(400, "分类 ID 无效")
		}
		if cid > 0 {
			cat, err := l.svcCtx.OjRepo.FindCategoryById(l.ctx, cid)
			if err != nil {
				return err
			}
			if cat == nil {
				return errorx.New(400, "分类不存在")
			}
		}
		row.CategoryId = cid
	}
	if req.Languages != nil {
		row.AllowedLanguages = ojmodel.JoinLanguages(req.Languages)
	}
	if v, err := convert.Int64FromStringDef(req.Status, row.Status); err == nil && strings.TrimSpace(req.Status) != "" {
		row.Status = v
	}
	if strings.TrimSpace(req.Visibility) != "" {
		v, _ := convert.Int64FromStringDef(req.Visibility, row.Visibility)
		if v != ojmodel.ProblemVisibilityPrivate {
			v = ojmodel.ProblemVisibilityPublic
		}
		row.Visibility = v
	}
	row.UpdatedBy = op
	if err := l.svcCtx.OjRepo.SaveProblem(l.ctx, row); err != nil {
		return err
	}
	if req.Samples != nil {
		_ = l.svcCtx.OjRepo.ReplaceSamples(l.ctx, row.Id, samplesFromReq(req.Samples))
	}
	if req.Tags != nil {
		if tagIds, err := l.svcCtx.OjRepo.EnsureTags(l.ctx, req.Tags); err == nil {
			_ = l.svcCtx.OjRepo.ReplaceProblemTags(l.ctx, row.Id, tagIds)
		}
	}
	operlog.SetSummary(l.ctx, "更新题目「"+row.Title+"」")
	return nil
}
