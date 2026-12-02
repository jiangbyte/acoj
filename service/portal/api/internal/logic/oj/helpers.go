package oj

import (
	"strconv"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

/** 提交状态码转前端语义字符串，便于轮询/展示。 */
func formatSubmissionStatus(status int64) string {
	switch status {
	case ojmodel.SubmissionPending:
		return "pending"
	case ojmodel.SubmissionJudging:
		return "judging"
	case ojmodel.SubmissionDone:
		return "done"
	default:
		return "pending"
	}
}

/** 提交类型对外字符串：formal / sample。 */
func formatSubmitKind(kind int64) string {
	if kind == ojmodel.SubmitKindSample {
		return "sample"
	}
	return "formal"
}

/** 解析前端提交类型，非法值回落 formal。 */
func parseSubmitKind(raw string) int64 {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "sample", "test":
		return ojmodel.SubmitKindSample
	default:
		return ojmodel.SubmitKindFormal
	}
}

func toPortalProblem(p *ojmodel.Problem, tags []string, samples []ojmodel.Sample, categoryName string) types.PortalProblemInfo {
	info := types.PortalProblemInfo{
		Id: idconvert.FormatID(p.Id), ProblemKey: p.ProblemKey, Title: p.Title,
		StatementFormat: p.StatementFormat, Description: p.Description,
		InputDesc: p.InputDesc, OutputDesc: p.OutputDesc, Hint: p.Hint,
		TimeLimitMs: strconv.FormatInt(p.TimeLimitMs, 10), MemoryLimitMb: strconv.FormatInt(p.MemoryLimitMb, 10),
		Difficulty: strconv.FormatInt(p.Difficulty, 10), Source: p.Source,
		CategoryId: idconvert.FormatID(p.CategoryId), CategoryName: categoryName,
		Languages: ojmodel.EffectiveLanguages(p.AllowedLanguages),
		Tags: tags,
		SubmitCount: strconv.FormatInt(p.SubmitCount, 10), AcceptCount: strconv.FormatInt(p.AcceptCount, 10),
	}
	if info.Tags == nil {
		info.Tags = []string{}
	}
	if info.Languages == nil {
		info.Languages = []string{}
	}
	info.Samples = make([]types.PortalProblemSample, 0, len(samples))
	for _, s := range samples {
		info.Samples = append(info.Samples, types.PortalProblemSample{InputText: s.InputText, OutputText: s.OutputText})
	}
	return info
}
