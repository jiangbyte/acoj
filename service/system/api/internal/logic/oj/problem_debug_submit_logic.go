// Code scaffolded by goctl. Safe to edit.
package oj

import (
	"context"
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

type ProblemDebugSubmitLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProblemDebugSubmitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProblemDebugSubmitLogic {
	return &ProblemDebugSubmitLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端调试提交：草稿也可用；sample 跑样例，debug 跑正式测例且不计公开统计。
 */
func (l *ProblemDebugSubmitLogic) ProblemDebugSubmit(req *types.ProblemDebugSubmitReq) (resp *types.IdResp, err error) {
	// 1. 权限与题目
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjProblemUpdate); err != nil {
		return nil, err
	}
	pid, err := idconvert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	p, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, pid)
	if err != nil || p == nil {
		return nil, errorx.New(404, "题目不存在")
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))

	// 2. 语言与源码
	lang := strings.ToLower(strings.TrimSpace(req.Language))
	if !ojmodel.LanguageAllowed(p.AllowedLanguages, lang) {
		return nil, errorx.New(400, "该题目不支持此语言")
	}
	code := req.SourceCode
	if strings.TrimSpace(code) == "" {
		return nil, errorx.New(400, "源代码不能为空")
	}
	if len(code) > 256*1024 {
		return nil, errorx.New(400, "源代码过长")
	}

	// 3. 解析 kind：默认 debug（正式测例）
	kind := ojmodel.SubmitKindDebug
	switch strings.ToLower(strings.TrimSpace(req.SubmitKind)) {
	case "sample", "test":
		kind = ojmodel.SubmitKindSample
	case "debug", "formal", "":
		kind = ojmodel.SubmitKindDebug
	default:
		return nil, errorx.New(400, "submit_kind 仅支持 sample 或 debug")
	}
	if kind == ojmodel.SubmitKindSample {
		samples, err := l.svcCtx.OjRepo.ListSamples(l.ctx, pid)
		if err != nil {
			return nil, err
		}
		if len(samples) == 0 {
			return nil, errorx.New(400, "题目暂无样例")
		}
	} else {
		cases, err := l.svcCtx.OjRepo.ListTestcases(l.ctx, pid, true)
		if err != nil {
			return nil, err
		}
		if len(cases) == 0 {
			return nil, errorx.New(400, "题目暂无正式测例")
		}
	}

	// 4. 入队；不计公开提交数
	row := &ojmodel.Submission{
		UserId: uid, ProblemId: pid, Language: lang, SubmitKind: kind, SourceCode: code,
		Status: ojmodel.SubmissionPending, Verdict: ojmodel.VerdictPending,
	}
	if err := l.svcCtx.OjRepo.CreateSubmission(l.ctx, row); err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "调试提交题目「"+p.Title+"」")
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
