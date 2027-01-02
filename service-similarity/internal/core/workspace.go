package core

import (
	"context"
	"encoding/json"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"service-similarity/internal/config"
	"service-similarity/internal/database/model"
	"service-similarity/internal/database/repository"
	"service-similarity/internal/mq"
	"service-similarity/internal/similarity"
	"service-similarity/internal/svc"
	"service-similarity/internal/utils"
)

const persistBatchSize = 999

type Workspace struct {
	ctx               context.Context
	config            config.Config
	startTime         time.Time
	similarityMessage mq.SimilarityMessage
	svcCtx            *svc.ServiceContext
	mu                sync.RWMutex
	isCleaned         bool
}

// 预分配的错误变量，避免重复创建
var (
	ErrGetLibrariesFailed = "获取样本库失败"
	ErrParseTokenFailed   = "解析 CodeToken JSON 失败"
	ErrBatchCreateFailed  = "批量插入 TaskSimilarity 记录失败"
)

func NewWorkspace(ctx context.Context, config config.Config, similarityMessage mq.SimilarityMessage, svcCtx *svc.ServiceContext) (*Workspace, *mq.SimilarityResultMessage) {
	return &Workspace{
		ctx:               ctx,
		startTime:         time.Now(),
		config:            config,
		similarityMessage: similarityMessage,
		svcCtx:            svcCtx,
		isCleaned:         false,
	}, nil
}

func (w *Workspace) buildResponse(isOk bool) *mq.SimilarityResultMessage {
	return &mq.SimilarityResultMessage{
		ReportID:  w.similarityMessage.ReportID,
		TaskID:    w.similarityMessage.TaskID,
		Threshold: w.similarityMessage.Threshold,
		TaskType:  w.similarityMessage.TaskType,
		IsOK:      isOk,
	}
}

// calculateSimilarityScorePrecise 委托 similarity 包，保证与离线对照命令同一实现。
func calculateSimilarityScorePrecise(matches int, submitTokens, libraryTokens []int) float64 {
	return similarity.SimilarityScorePrecise(matches, submitTokens, libraryTokens)
}

// parseCodeTokens 解析 CodeToken JSON，添加错误处理
func parseCodeTokens(codeToken string, id string) ([]int, error) {
	var tokens []int
	if err := json.Unmarshal([]byte(codeToken), &tokens); err != nil {
		logx.Infof("%s (ID: %s): %v", ErrParseTokenFailed, id, err)
		return nil, err
	}
	return tokens, nil
}

// precomputeTokens 预处理所有样本的 tokens，避免重复解析
func (w *Workspace) precomputeTokens(sampleLibraries []model.DataLibrary) (map[string][]int, []model.DataLibrary) {
	validSamples := make([]model.DataLibrary, 0, len(sampleLibraries))
	tokenCache := make(map[string][]int, len(sampleLibraries))

	for i, sample := range sampleLibraries {
		tokens, err := parseCodeTokens(sample.CodeToken, sample.ID)
		if err != nil {
			continue // 跳过解析失败的样本
		}
		if len(tokens) == 0 {
			logx.Infof("样本 token 为空，跳过相似度计算 (ID: %s)", sample.ID)
			continue
		}
		tokenCache[sample.ID] = tokens
		validSamples = append(validSamples, sampleLibraries[i])
	}

	return tokenCache, validSamples
}

// computeSimilarities 并行计算相似度，避免重复组合 使用组合数公式 C(n,2) = n*(n-1)/2 来计算预期的记录数量
// 避免了重复的 A-B 和 B-A 比较
// 外层循环 i 从 0 到 len(validSamples)-1
// 内层循环 j 从 i+1 到 len(validSamples)-1
// 这样确保每个组合 (i,j) 只比较一次，且 i < j
// 计算阶段只保留分数、匹配块和样本标识，源码与 token 原文留到落库时再回填。
func (w *Workspace) computeSimilarities(validSamples []model.DataLibrary, tokenCache map[string][]int) ([]*model.TaskSimilarity, error) {
	var (
		taskSimilarities []*model.TaskSimilarity
		mu               sync.Mutex
		wg               sync.WaitGroup
	)

	concurrency := w.getOptimalConcurrency(len(validSamples))
	semaphore := make(chan struct{}, concurrency)

	totalPairs := len(validSamples) * (len(validSamples) - 1) / 2
	taskSimilarities = make([]*model.TaskSimilarity, 0, totalPairs)

	for i := 0; i < len(validSamples); i++ {
		if err := w.ctx.Err(); err != nil {
			wg.Wait()
			return nil, err
		}
		logx.Infof("开始处理 %s", validSamples[i].ID)
		for j := i + 1; j < len(validSamples); j++ {
			sample1 := validSamples[i]
			sample2 := validSamples[j]

			select {
			case semaphore <- struct{}{}:
			case <-w.ctx.Done():
				wg.Wait()
				return nil, w.ctx.Err()
			}
			if err := w.ctx.Err(); err != nil {
				<-semaphore
				wg.Wait()
				return nil, err
			}
			wg.Add(1)

			go func(s1, s2 model.DataLibrary) {
				defer wg.Done()
				defer func() { <-semaphore }()
				w.acquireGSTSlot()
				defer w.releaseGSTSlot()

				tokens1 := tokenCache[s1.ID]
				tokens2 := tokenCache[s2.ID]

				minMatch := w.similarityMessage.MinMatchLength
				if minMatch < 1 {
					minMatch = 8 // 与 admin UI / Java 默认对齐
				}
				matches, tiles := similarity.GreedyStringTilingTiles(tokens1, tokens2, minMatch)
				similarityScore := calculateSimilarityScorePrecise(matches, tokens1, tokens2)
				tileJSON, _ := json.Marshal(tiles)

				taskSimilarity := w.createSlimTaskSimilarity(&s1, &s2, similarityScore, string(tileJSON))

				mu.Lock()
				taskSimilarities = append(taskSimilarities, taskSimilarity)
				mu.Unlock()
			}(sample1, sample2)
		}
	}

	wg.Wait()
	if err := w.ctx.Err(); err != nil {
		return nil, err
	}
	return taskSimilarities, nil
}

func (w *Workspace) acquireGSTSlot() {
	if w.svcCtx == nil || w.svcCtx.GSTSlots == nil {
		return
	}
	w.svcCtx.GSTSlots <- struct{}{}
}

func (w *Workspace) releaseGSTSlot() {
	if w.svcCtx == nil || w.svcCtx.GSTSlots == nil {
		return
	}
	<-w.svcCtx.GSTSlots
}

// getOptimalConcurrency 按样本规模给 pair worker 上限，同时不超过 GOMAXPROCS。
func (w *Workspace) getOptimalConcurrency(sampleCount int) int {
	want := 2
	switch {
	case sampleCount <= 10:
		want = 2
	case sampleCount <= 50:
		want = 4
	case sampleCount <= 100:
		want = 8
	default:
		want = 16
	}

	procs := runtime.GOMAXPROCS(0)
	if procs < 1 {
		procs = 1
	}
	if want > procs {
		return procs
	}
	return want
}

// Execute 优化后的执行方法
func (w *Workspace) Execute() *mq.SimilarityResultMessage {
	startTime := time.Now()
	logx.Infof("开始执行 %v", w.similarityMessage.TaskID)

	w.mu.Lock()
	defer w.mu.Unlock()

	// === 新增：关键 nil 检查 ===
	if w.svcCtx == nil {
		logx.Error("svcCtx 为 nil，无法执行任务")
		return w.buildResponse(false)
	}

	libRepo := w.svcCtx.DataLibraryRepo()
	taskRepo := w.svcCtx.TaskSimilarityRepo()
	if libRepo == nil || taskRepo == nil {
		logx.Error("DataLibraryRepo 或 TaskSimilarityRepo 为 nil")
		return w.buildResponse(false)
	}
	// ==========================

	// 检查上下文是否已取消
	if err := w.ctx.Err(); err != nil {
		logx.Errorf("任务执行前上下文已取消: %v", err)
		return w.buildResponse(false)
	}

	logx.Infof("开始获取样本库数据 %v", w.similarityMessage.LibIDs)
	sampleLibraries, err := libRepo.GetLibrariesByIDs(w.similarityMessage.LibIDs)
	if err != nil {
		logx.Errorf("%s: %v", ErrGetLibrariesFailed, err)
		return w.buildResponse(false)
	}

	logx.Infof("成功获取样本库数据 %v", len(w.similarityMessage.LibIDs))
	if len(sampleLibraries) == 0 {
		logx.Info("未找到有效的样本库数据")
		return w.buildResponse(false) // 空数据
	}

	// 预处理 tokens
	tokenCache, validSamples := w.precomputeTokens(sampleLibraries)
	if len(validSamples) < 2 {
		logx.Info("有效样本数量不足，无法进行相似度计算")
		return w.buildResponse(false)
	}
	sortSamplesByID(validSamples)

	logx.Infof("开始计算相似度 %v", w.similarityMessage.TaskID)
	// 并行计算相似度
	taskSimilarities, err := w.computeSimilarities(validSamples, tokenCache)
	if err != nil {
		logx.Errorf("计算相似度被中止: %v", err)
		return w.buildResponse(false)
	}

	logx.Infof("成功计算 %d 个样本的相似度", len(taskSimilarities))

	if len(taskSimilarities) > 0 {
		sort.Slice(taskSimilarities, func(i, j int) bool {
			if taskSimilarities[i].SubmitLibraryID != taskSimilarities[j].SubmitLibraryID {
				return taskSimilarities[i].SubmitLibraryID < taskSimilarities[j].SubmitLibraryID
			}
			if taskSimilarities[i].OriginLibraryID != taskSimilarities[j].OriginLibraryID {
				return taskSimilarities[i].OriginLibraryID < taskSimilarities[j].OriginLibraryID
			}
			return taskSimilarities[i].ID < taskSimilarities[j].ID
		})
		librariesByID := indexLibrariesByID(validSamples)
		if err := w.persistTaskSimilarities(taskRepo, taskSimilarities, librariesByID); err != nil {
			logx.Errorf("%s: %v", ErrBatchCreateFailed, err)
			return w.buildResponse(false)
		}
		logx.Infof("成功幂等写入 %d 条 TaskSimilarity 记录", len(taskSimilarities))
	}

	response := w.buildResponse(true)
	totalTime := time.Since(startTime)
	logx.Infof("Execute函数总执行耗时: %v，处理了 %d 个样本，生成 %d 条相似度记录",
		totalTime, len(validSamples), len(taskSimilarities))

	return response
}

func sortSamplesByID(samples []model.DataLibrary) {
	sort.Slice(samples, func(i, j int) bool {
		return samples[i].ID < samples[j].ID
	})
}

func indexLibrariesByID(samples []model.DataLibrary) map[string]model.DataLibrary {
	indexed := make(map[string]model.DataLibrary, len(samples))
	for _, sample := range samples {
		indexed[sample.ID] = sample
	}
	return indexed
}

func (w *Workspace) persistTaskSimilarities(taskRepo repository.TaskSimilarityRepository, pairs []*model.TaskSimilarity, librariesByID map[string]model.DataLibrary) error {
	return taskRepo.UpsertTaskResultBatches(w.ctx, persistBatchSize, func(emit func([]*model.TaskSimilarity) error) error {
		batch := make([]*model.TaskSimilarity, 0, persistBatchSize)
		flush := func() error {
			if len(batch) == 0 {
				return nil
			}
			if err := emit(batch); err != nil {
				return err
			}
			batch = make([]*model.TaskSimilarity, 0, persistBatchSize)
			return nil
		}
		for _, pair := range pairs {
			row := *pair
			hydrateTaskSimilarity(&row, librariesByID)
			batch = append(batch, &row)
			if len(batch) >= persistBatchSize {
				if err := flush(); err != nil {
					return err
				}
			}
		}
		return flush()
	})
}

func hydrateTaskSimilarity(row *model.TaskSimilarity, librariesByID map[string]model.DataLibrary) {
	if submit, ok := librariesByID[row.SubmitLibraryID]; ok {
		row.SubmitCode = submit.Code
		row.SubmitCodeLength = submit.CodeLength
		row.SubmitCodeToken = submit.CodeToken
		row.SubmitTokenName = submit.CodeTokenName
		row.SubmitTokenTexts = submit.CodeTokenTexts
	}
	if origin, ok := librariesByID[row.OriginLibraryID]; ok {
		row.OriginCode = origin.Code
		row.OriginCodeLength = origin.CodeLength
		row.OriginCodeToken = origin.CodeToken
		row.OriginTokenName = origin.CodeTokenName
		row.OriginTokenTexts = origin.CodeTokenTexts
	}
}

// createSlimTaskSimilarity 只写入比对结果和样本标识，避免在内存里复制 19900 份源码。
func (w *Workspace) createSlimTaskSimilarity(sample1, sample2 *model.DataLibrary, similarityScore float64, matchTiles string) *model.TaskSimilarity {
	now := time.Now()
	return &model.TaskSimilarity{
		ID:              utils.GenerateID(),
		TaskID:          w.similarityMessage.TaskID,
		SubmitLibraryID: sample1.ID,
		OriginLibraryID: sample2.ID,
		TaskType:        true,
		ProblemID:       sample1.ProblemID,
		ModuleId:        sample1.ModuleId,
		ModuleType:      sample1.ModuleType,
		Language:        sample1.Language,
		Similarity:      similarityScore,
		MatchTiles:      matchTiles,

		SubmitUser:       sample1.UserID,
		SubmitCodeLength: sample1.CodeLength,
		SubmitID:         sample1.SubmitID,
		SubmitTime:       sample1.SubmitTime,

		OriginUser:       sample2.UserID,
		OriginCodeLength: sample2.CodeLength,
		OriginID:         sample2.SubmitID,
		OriginTime:       sample2.SubmitTime,

		CreateTime: &now,
		CreateUser: "0",
		UpdateTime: &now,
		UpdateUser: "0",
	}
}

// Cleanup 清理资源的方法
func (w *Workspace) Cleanup() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isCleaned {
		return
	}

	// 执行清理操作
	logx.Infof("清理工作空间 %v", w.similarityMessage.TaskID)
	w.isCleaned = true
}
