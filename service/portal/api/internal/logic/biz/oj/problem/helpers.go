package problem

import (
	"strconv"

	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

func toPortalProblem(p *ojmodel.Problem, tags []string, samples []ojmodel.Sample, categoryName string) types.PortalProblemInfo {
	info := types.PortalProblemInfo{
		Id: idconvert.FormatID(p.Id), ProblemKey: p.ProblemKey, Title: p.Title,
		StatementFormat: p.StatementFormat, Description: p.Description,
		InputDesc: p.InputDesc, OutputDesc: p.OutputDesc, Hint: p.Hint,
		TimeLimitMs: strconv.FormatInt(p.TimeLimitMs, 10), MemoryLimitMb: strconv.FormatInt(p.MemoryLimitMb, 10),
		Difficulty: strconv.FormatInt(p.Difficulty, 10), Source: p.Source,
		CategoryId: idconvert.FormatID(p.CategoryId), CategoryName: categoryName,
		Languages:   ojmodel.EffectiveLanguages(p.AllowedLanguages),
		Tags:        tags,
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
