package oj

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/sandbox"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalSubmitLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalSubmitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalSubmitLogic {
	return &PortalSubmitLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 创建提交：formal 跑正式测例并计入题目统计；sample 仅测样例，不计入通过/提交数。
 */
func (l *PortalSubmitLogic) PortalSubmit(req *types.PortalSubmitReq) (resp *types.IdResp, err error) {
	// 1. 登录与题目校验
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	pid, err := idconvert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	p, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, pid)
	if err != nil || p == nil || p.Status != ojmodel.ProblemStatusPublished {
		return nil, errorx.New(404, "题目不存在")
	}

	// 2. 语言 / 源码 / 提交类型
	lang := strings.ToLower(strings.TrimSpace(req.Language))
	if _, _, _, _, ok := sandbox.LangSteps(lang); !ok {
		return nil, errorx.New(400, "不支持的语言，请使用 c / cpp / go")
	}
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
	kind := parseSubmitKind(req.SubmitKind)

	// 3. 样例提交需题目已有样例，避免空跑
	if kind == ojmodel.SubmitKindSample {
		samples, err := l.svcCtx.OjRepo.ListSamples(l.ctx, pid)
		if err != nil {
			return nil, err
		}
		if len(samples) == 0 {
			return nil, errorx.New(400, "题目暂无样例，无法测试提交")
		}
	}

	// 4. 落库；正式提交才累计题目提交数
	row := &ojmodel.Submission{
		UserId: uid, ProblemId: pid, Language: lang, SubmitKind: kind, SourceCode: code,
		Status: ojmodel.SubmissionPending, Verdict: ojmodel.VerdictPending,
	}
	if err := l.svcCtx.OjRepo.CreateSubmission(l.ctx, row); err != nil {
		return nil, err
	}
	if kind == ojmodel.SubmitKindFormal {
		_ = l.svcCtx.OjRepo.IncrProblemStats(l.ctx, pid, false)
	}
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
