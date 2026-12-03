package problem

import (
	"github.com/jiangbyte/acoj/common/convert"
	"fmt"
	"strconv"
	"strings"

	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)




func toProblemInfo(p *ojmodel.Problem, tags []string, samples []ojmodel.Sample, tcCount int64, categoryName string) types.ProblemInfo {
	info := types.ProblemInfo{
		Id:              idconvert.FormatID(p.Id),
		ProblemKey:      p.ProblemKey,
		Title:           p.Title,
		StatementFormat: p.StatementFormat,
		Description:     p.Description,
		InputDesc:       p.InputDesc,
		OutputDesc:      p.OutputDesc,
		Hint:            p.Hint,
		TimeLimitMs:     strconv.FormatInt(p.TimeLimitMs, 10),
		MemoryLimitMb:   strconv.FormatInt(p.MemoryLimitMb, 10),
		OutputLimitKb:   strconv.FormatInt(p.OutputLimitKb, 10),
		Difficulty:      strconv.FormatInt(p.Difficulty, 10),
		Source:          p.Source,
		CategoryId:      idconvert.FormatID(p.CategoryId),
		CategoryName:    categoryName,
		Languages:       ojmodel.EffectiveLanguages(p.AllowedLanguages),
		Status:          strconv.FormatInt(p.Status, 10),
		Visibility:      strconv.FormatInt(p.Visibility, 10),
		SpjMode:         p.SpjMode,
		SyncVersion:     strconv.FormatUint(p.SyncVersion, 10),
		SyncedAt:        convert.TimePtrToString(p.SyncedAt),
		TestcaseCount:   strconv.FormatInt(tcCount, 10),
		SubmitCount:     strconv.FormatInt(p.SubmitCount, 10),
		AcceptCount:     strconv.FormatInt(p.AcceptCount, 10),
		Tags:            tags,
		CreatedAt:       convert.TimeToString(p.CreatedAt),
		UpdatedAt:       convert.TimeToString(p.UpdatedAt),
	}
	if info.Tags == nil {
		info.Tags = []string{}
	}
	if info.Languages == nil {
		info.Languages = []string{}
	}
	info.Samples = make([]types.ProblemSampleItem, 0, len(samples))
	for _, s := range samples {
		info.Samples = append(info.Samples, types.ProblemSampleItem{
			InputText:  s.InputText,
			OutputText: s.OutputText,
			Sort:       strconv.FormatInt(s.Sort, 10),
		})
	}
	return info
}

func samplesFromReq(items []types.ProblemSampleItem) []ojmodel.Sample {
	out := make([]ojmodel.Sample, 0, len(items))
	for i, it := range items {
		sort := int64(i)
		if v, err := convert.Int64FromStringDef(it.Sort, int64(i)); err == nil {
			sort = v
		}
		out = append(out, ojmodel.Sample{
			InputText:  it.InputText,
			OutputText: it.OutputText,
			Sort:       sort,
		})
	}
	return out
}

func autoProblemKey(id uint64) string {
	return fmt.Sprintf("P%d", id)
}



/** 解析分类 ID；空串视为 0（未分类）。 */
func parseCategoryId(raw string) (uint64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0" {
		return 0, nil
	}
	return idconvert.ParseID(raw)
}
