package similarity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/similarity"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	similarityDefaultThreshold = 0.3
	similarityPollInterval     = 2 * time.Second
	similarityPollTimeout      = 30 * time.Minute
	similaritySubmitRetries    = 8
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
	if err != nil || v <= 0 || v > 1 {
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

// startSimilarityBatchWorker 后台轮询各 run、落盘并汇总批次（事务外远程 IO）。
func startSimilarityBatchWorker(svcCtx *svc.ServiceContext, batchID uint64) {
	go func() {
		ctx := context.Background()
		log := logx.WithContext(ctx)
		batch, err := svcCtx.OjRepo.FindSimilarityBatchById(ctx, batchID)
		if err != nil || batch == nil {
			log.Errorf("similarity batch %d load: %v", batchID, err)
			return
		}
		runs, err := svcCtx.OjRepo.ListSimilarityRunsByBatch(ctx, batchID)
		if err != nil {
			log.Errorf("similarity batch %d list runs: %v", batchID, err)
			return
		}
		batch.Status = ojmodel.SimilarityStatusRunning
		_ = svcCtx.OjRepo.SaveSimilarityBatch(ctx, batch)

		var pairTotal int64
		var maxSim float64
		var done, failed int64
		for i := range runs {
			run := &runs[i]
			if run.Status == ojmodel.SimilarityStatusFailed {
				failed++
				continue
			}
			if run.Status == ojmodel.SimilarityStatusDone {
				done++
				pairTotal += run.PairCount
				if run.MaxSimilarity > maxSim {
					maxSim = run.MaxSimilarity
				}
				continue
			}
			if err := pollAndPersistSimilarityRun(ctx, svcCtx, batch, run); err != nil {
				run.Status = ojmodel.SimilarityStatusFailed
				run.ErrorMessage = truncateMsg(err.Error(), 900)
				_ = svcCtx.OjRepo.SaveSimilarityRun(ctx, run)
				failed++
				log.Errorf("similarity run %d failed: %v", run.Id, err)
				continue
			}
			done++
			pairTotal += run.PairCount
			if run.MaxSimilarity > maxSim {
				maxSim = run.MaxSimilarity
			}
		}
		batch.RunDone = done
		batch.RunFailed = failed
		batch.PairCount = pairTotal
		batch.MaxSimilarity = maxSim
		if failed > 0 && done == 0 {
			batch.Status = ojmodel.SimilarityStatusFailed
			if batch.Message == "" {
				batch.Message = "全部子任务失败"
			}
		} else if failed > 0 {
			batch.Status = ojmodel.SimilarityStatusDone
			batch.Message = strings.TrimSpace(batch.Message + fmt.Sprintf("；%d 组失败", failed))
		} else {
			batch.Status = ojmodel.SimilarityStatusDone
		}
		_ = svcCtx.OjRepo.SaveSimilarityBatch(ctx, batch)
	}()
}

func pollAndPersistSimilarityRun(ctx context.Context, svcCtx *svc.ServiceContext, batch *ojmodel.OjContestSimilarityBatch, run *ojmodel.OjContestSimilarityRun) error {
	client := svcCtx.SimilarityClient
	if client == nil {
		return errors.New("similarity 客户端未配置")
	}
	if strings.TrimSpace(run.JobId) == "" {
		return errors.New("缺少 job_id")
	}
	deadline := time.Now().Add(similarityPollTimeout)
	for {
		if time.Now().After(deadline) {
			return errors.New("轮询超时")
		}
		st, err := client.GetJob(ctx, run.JobId)
		if err != nil {
			return err
		}
		run.Status = ojmodel.SimilarityStatusRunning
		_ = svcCtx.OjRepo.SaveSimilarityRun(ctx, run)
		switch st.Status {
		case "done":
			return persistSimilarityRunResult(ctx, svcCtx, batch, run, st)
		case "failed":
			msg := st.Error
			if msg == "" {
				msg = "引擎任务失败"
			}
			return errors.New(msg)
		default:
			time.Sleep(similarityPollInterval)
		}
	}
}

func persistSimilarityRunResult(ctx context.Context, svcCtx *svc.ServiceContext, batch *ojmodel.OjContestSimilarityBatch, run *ojmodel.OjContestSimilarityRun, st *similarity.JobStatus) error {
	client := svcCtx.SimilarityClient
	pairsRaw, err := client.GetResultFile(ctx, run.JobId, "pairs")
	if err != nil {
		return fmt.Errorf("下载 pairs: %w", err)
	}
	manifestRaw, err := client.GetResultFile(ctx, run.JobId, "manifest")
	if err != nil {
		return fmt.Errorf("下载 manifest: %w", err)
	}
	var parseErrRaw []byte
	if strings.TrimSpace(st.ParseErrorsFile) != "" {
		if b, e := client.GetResultFile(ctx, run.JobId, "parse_errors"); e == nil {
			parseErrRaw = b
		}
	}
	dir := ojmodel.SimilarityResultDir(svcCtx.SimilarityResultRoot, batch.ContestId, batch.Id, run.ProblemId, run.Language)
	if err := ojmodel.WriteSimilarityResultFiles(dir, pairsRaw, manifestRaw, parseErrRaw); err != nil {
		return fmt.Errorf("落盘: %w", err)
	}
	pairs, err := ojmodel.ReadSimilarityPairs(dir)
	if err != nil {
		return fmt.Errorf("解析 pairs: %w", err)
	}
	summary, _ := json.Marshal(st)
	run.ResultDir = dir
	run.PairCount = int64(len(pairs))
	run.MaxSimilarity = st.MaxSimilarity
	run.SummaryJSON = string(summary)
	run.Status = ojmodel.SimilarityStatusDone
	run.ErrorMessage = ""
	return svcCtx.OjRepo.SaveSimilarityRun(ctx, run)
}

func submitSimilarityJobWithRetry(ctx context.Context, client *similarity.Client, req *similarity.JobSubmitReq) (*similarity.JobSubmitResp, error) {
	var last error
	backoff := time.Second
	for i := 0; i < similaritySubmitRetries; i++ {
		resp, err := client.SubmitJob(ctx, req)
		if err == nil {
			return resp, nil
		}
		var tooMany *similarity.ErrTooManyJobs
		if errors.As(err, &tooMany) {
			last = err
			time.Sleep(backoff)
			if backoff < 16*time.Second {
				backoff *= 2
			}
			continue
		}
		return nil, err
	}
	if last == nil {
		last = errors.New("提交失败")
	}
	return nil, last
}

func truncateMsg(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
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
		if err := ojmodel.ScanSimilarityPairBriefs(run.ResultDir, func(p ojmodel.SimilarityPairBrief) error {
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
		}); err != nil {
			return err
		}
	}
	return nil
}
