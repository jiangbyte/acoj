package similarity

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

const (
	similarityDefaultThreshold = 0.3
)

// similarityGroupKey 题目×语言分组键。
type similarityGroupKey struct {
	ProblemId uint64
	Language  string
}

// pickLatestFormalAC 每用户每题每语言保留最新 AC（输入已按 created_at 降序）。
func pickLatestFormalAC(rows []ojmodel.FormalACSubmission) map[similarityGroupKey][]ojmodel.FormalACSubmission {
	seen := make(map[string]struct{})
	out := make(map[similarityGroupKey][]ojmodel.FormalACSubmission)
	for _, row := range rows {
		engineLang := ojmodel.MapSimilarityEngineLanguage(row.Language)
		if engineLang == "" {
			continue
		}
		uk := fmt.Sprintf("%d:%d:%s", row.ProblemId, row.UserId, engineLang)
		if _, ok := seen[uk]; ok {
			continue
		}
		seen[uk] = struct{}{}
		key := similarityGroupKey{ProblemId: row.ProblemId, Language: engineLang}
		out[key] = append(out[key], ojmodel.FormalACSubmission{
			Id:         row.Id,
			UserId:     row.UserId,
			ProblemId:  row.ProblemId,
			Language:   engineLang,
			SourceCode: row.SourceCode,
			CreatedAt:  row.CreatedAt,
		})
	}
	return out
}

func parseSimilarityThreshold(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return similarityDefaultThreshold, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || !(v > 0 && v <= 1) {
		return 0, fmt.Errorf("阈值无效")
	}
	return v, nil
}

func formatSimilarity(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}

func mapBatchBrief(b *ojmodel.OjContestSimilarityBatch) types.OjContestSimilarityBatchBrief {
	if b == nil {
		return types.OjContestSimilarityBatchBrief{}
	}
	return types.OjContestSimilarityBatchBrief{
		Id:            convert.FormatID(b.Id),
		ProblemId:     convert.FormatID(b.ProblemId),
		Status:        b.Status,
		Threshold:     formatSimilarity(b.Threshold),
		RunTotal:      strconv.FormatInt(b.RunTotal, 10),
		RunDone:       strconv.FormatInt(b.RunDone, 10),
		RunFailed:     strconv.FormatInt(b.RunFailed, 10),
		PairCount:     strconv.FormatInt(b.PairCount, 10),
		MaxSimilarity: formatSimilarity(b.MaxSimilarity),
		Message:       b.Message,
		CreatedAt:     b.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// reportPairRow 报告用可疑对（轻量字段，不含 matches）。
type reportPairRow struct {
	ProblemId     uint64
	Label         string
	Language      string
	Similarity    float64
	SubmissionAId uint64
	SubmissionBId uint64
	UserAId       uint64
	UserBId       uint64
}

/**
 * 流式扫描批次下已完成 run 的 pairs.jsonl（按题/最低相似度过滤）。
 * 不整文件装载、不解析 matches；禁止用大 page 当全量 list。
 */
func forEachBatchReportPair(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
	batch *ojmodel.OjContestSimilarityBatch,
	problemFilter uint64,
	minSim float64,
	fn func(reportPairRow) error,
) error {
	// 1. 列出 run 与题号标签
	runs, err := svcCtx.OjRepo.ListSimilarityRunsByBatch(ctx, batch.Id)
	if err != nil {
		return err
	}
	probs, err := svcCtx.OjRepo.ListContestProblems(ctx, batch.ContestId)
	if err != nil {
		return err
	}
	labelByPid := make(map[uint64]string, len(probs))
	for _, p := range probs {
		labelByPid[p.ProblemId] = p.Label
	}

	// 2. 逐 run 流式扫描；过滤未完成 / 非目标题 / 低于阈值
	for _, run := range runs {
		if run.Status != ojmodel.SimilarityStatusDone || run.ResultDir == "" {
			continue
		}
		if problemFilter > 0 && run.ProblemId != problemFilter {
			continue
		}
		label := labelByPid[run.ProblemId]
		pid, lang := run.ProblemId, run.Language
		dir, cleanup, err := reportDirectory(ctx, run)
		if err != nil {
			return err
		}
		err = ojmodel.ScanSimilarityPairBriefs(dir, func(p ojmodel.SimilarityPairBrief) error {
			if p.Similarity < minSim {
				return nil
			}
			aID, errA := convert.ParseID(p.A)
			bID, errB := convert.ParseID(p.B)
			if errA != nil || errB != nil || aID == 0 || bID == 0 {
				return nil
			}
			return fn(reportPairRow{
				ProblemId:     pid,
				Label:         label,
				Language:      lang,
				Similarity:    p.Similarity,
				SubmissionAId: aID,
				SubmissionBId: bID,
			})
		})
		cleanup()
		if err != nil {
			return err
		}
	}
	return nil
}
