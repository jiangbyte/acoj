package oj

import (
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

type ProblemCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemCreateLogic {
	return &ProblemCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ProblemCreateLogic) ProblemCreate(req *types.ProblemCreateReq) (resp *types.IdResp, err error) {
	// 1. 权限与标题校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjProblemCreate); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errorx.New(400, "标题不能为空")
	}
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	format := strings.TrimSpace(req.StatementFormat)
	if format == "" {
		format = "markdown"
	}
	tl, _ := parseInt64Def(req.TimeLimitMs, 1000)
	ml, _ := parseInt64Def(req.MemoryLimitMb, 256)
	ol, _ := parseInt64Def(req.OutputLimitKb, 16384)
	diff, _ := parseInt64Def(req.Difficulty, 1)
	status, _ := parseInt64Def(req.Status, ojmodel.ProblemStatusDraft)
	categoryId, err := parseCategoryId(req.CategoryId)
	if err != nil {
		return nil, errorx.New(400, "分类 ID 无效")
	}
	if categoryId > 0 {
		cat, err := l.svcCtx.OjRepo.FindCategoryById(l.ctx, categoryId)
		if err != nil {
			return nil, err
		}
		if cat == nil {
			return nil, errorx.New(400, "分类不存在")
		}
	}

	// 2. 落库题目
	row := &ojmodel.Problem{
		ProblemKey:      strings.TrimSpace(req.ProblemKey),
		Title:           title,
		StatementFormat: format,
		Description:     req.Description,
		InputDesc:       req.InputDesc,
		OutputDesc:      req.OutputDesc,
		Hint:            req.Hint,
		TimeLimitMs:     tl,
		MemoryLimitMb:   ml,
		OutputLimitKb:   ol,
		Difficulty:      diff,
		Source:           strings.TrimSpace(req.Source),
		CategoryId:       categoryId,
		AllowedLanguages: ojmodel.JoinLanguages(req.Languages),
		Status:           status,
		SpjMode:         "none",
		CreatedBy:       op,
		UpdatedBy:       op,
	}
	if err := l.svcCtx.OjRepo.CreateProblem(l.ctx, row); err != nil {
		return nil, err
	}
	if row.ProblemKey == "" {
		row.ProblemKey = autoProblemKey(row.Id)
		_ = l.svcCtx.OjRepo.SaveProblem(l.ctx, row)
	}

	// 3. 样例与标签
	_ = l.svcCtx.OjRepo.ReplaceSamples(l.ctx, row.Id, samplesFromReq(req.Samples))
	if tagIds, err := l.svcCtx.OjRepo.EnsureTags(l.ctx, req.Tags); err == nil {
		_ = l.svcCtx.OjRepo.ReplaceProblemTags(l.ctx, row.Id, tagIds)
	}
	operlog.SetSummary(l.ctx, "创建题目「"+title+"」")
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
