package submission

import (
	"context"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/sandbox"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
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
 * 创建提交：formal 跑正式测例；练习计入公开统计，竞赛提交不计入。
 */
func (l *PortalSubmitLogic) PortalSubmit(req *types.OjSubmitReq) (resp *types.IdResp, err error) {
	// 1. 登录与题目校验
	uid, err := convert.ParseID(reqctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "请先登录")
	}
	pid, err := convert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}

	var contestId, contestProblemId uint64
	var contest *ojmodel.OjContest
	if strings.TrimSpace(req.ContestId) != "" {
		contestId, err = convert.ParseID(req.ContestId)
		if err != nil || contestId == 0 {
			return nil, errorx.New(400, "竞赛 ID 无效")
		}
		contest, err = l.svcCtx.OjRepo.FindContestById(l.ctx, contestId)
		if err != nil || contest == nil || contest.Status == ojmodel.ContestStatusDraft {
			return nil, errorx.New(404, "竞赛不存在")
		}
		phase := ojmodel.ContestPhase(contest, time.Now())
		if phase != "running" {
			return nil, errorx.New(400, "不在比赛时间窗内，无法提交")
		}
		reg, e := l.svcCtx.OjRepo.FindContestRegistration(l.ctx, contestId, uid)
		if e != nil {
			return nil, e
		}
		if reg == nil {
			return nil, errorx.New(403, "请先报名竞赛")
		}
		cp, e := l.svcCtx.OjRepo.FindContestProblem(l.ctx, contestId, pid)
		if e != nil {
			return nil, e
		}
		if cp == nil {
			return nil, errorx.New(400, "题目不属于本竞赛")
		}
		contestProblemId = cp.Id
	}

	p, err := l.svcCtx.OjRepo.FindProblemById(l.ctx, pid)
	if err != nil || p == nil {
		return nil, errorx.New(404, "题目不存在")
	}
	// 练习仅公开已发布；竞赛绑定题允许私有/未进题库（赛题保密）
	if contestId == 0 && (p.Status != ojmodel.ProblemStatusPublished || p.Visibility != ojmodel.ProblemVisibilityPublic) {
		return nil, errorx.New(404, "题目不存在")
	}

	// 2. 语言 / 源码 / 提交类型
	lang := strings.ToLower(strings.TrimSpace(req.Language))
	if _, _, _, ok := sandbox.LangSteps(lang); !ok {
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
	kind := ojmodel.ParseSubmitKind(req.SubmitKind)
	if contestId > 0 && kind == ojmodel.SubmitKindSample {
		return nil, errorx.New(400, "竞赛中请提交正式测例")
	}
	sourcePublic, err := resolveSourcePublic(kind, contestId, req.SourcePublic)
	if err != nil {
		return nil, err
	}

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

	// 4. 落库；仅练习正式提交累计公开统计
	row := &ojmodel.OjSubmission{
		UserId: uid, ProblemId: pid, ContestId: contestId, ContestProblemId: contestProblemId,
		Language: lang, SubmitKind: kind, SourceCode: code, SourcePublic: sourcePublic,
		Status: ojmodel.SubmissionPending, Verdict: ojmodel.VerdictPending,
	}
	if err := l.svcCtx.OjRepo.CreateSubmission(l.ctx, row); err != nil {
		return nil, err
	}
	if kind == ojmodel.SubmitKindFormal && contestId == 0 {
		_ = l.svcCtx.OjRepo.IncrProblemStats(l.ctx, pid, false)
	}
	return &types.IdResp{Id: convert.FormatID(row.Id)}, nil
}

func resolveSourcePublic(kind int64, contestId uint64, raw string) (int64, error) {
	value := int64(1)
	if raw = strings.TrimSpace(raw); raw != "" {
		switch raw {
		case "1":
			value = 1
		case "0":
			value = 0
		default:
			return 0, errorx.New(400, "源码公开参数无效")
		}
	}
	// 公开源码仅支持练习正式提交；样例和竞赛提交始终私密。
	if contestId > 0 || kind != ojmodel.SubmitKindFormal {
		value = 0
	}
	return value, nil
}
