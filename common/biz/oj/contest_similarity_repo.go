package oj

import (
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/paging"
	"gorm.io/gorm"
)

// FormalACSubmission 竞赛正式 AC 源码行（查重收集用）。
type FormalACSubmission struct {
	Id         uint64
	UserId     uint64
	ProblemId  uint64
	Language   string
	SourceCode string
	CreatedAt  time.Time
}

// ListFormalACSourcesForSimilarity 拉取竞赛正式 AC 源码（含 source_code）；按 created_at 降序。
// problemIds 空则按 contest_id 全量；显式列清单，禁止 SELECT *。
func (r *Repo) ListFormalACSourcesForSimilarity(ctx context.Context, contestId uint64, problemIds []uint64) ([]FormalACSubmission, error) {
	if contestId == 0 {
		return nil, nil
	}
	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Table("oj_submission").
			Select("id, user_id, problem_id, language, source_code, created_at").
			Where("contest_id = ? AND submit_kind = ? AND status = ? AND verdict = ?",
				contestId, SubmitKindFormal, SubmissionDone, VerdictAC)
	}
	problemIds = paging.UniqueUint64s(problemIds)
	if len(problemIds) == 0 {
		var rows []FormalACSubmission
		if err := base().Order("created_at DESC").Find(&rows).Error; err != nil {
			return nil, err
		}
		return rows, nil
	}
	var rows []FormalACSubmission
	for _, batch := range paging.Chunk(problemIds, paging.InSize) {
		var part []FormalACSubmission
		if err := base().Where("problem_id IN ?", batch).
			Order("created_at DESC").
			Find(&part).Error; err != nil {
			return nil, err
		}
		rows = append(rows, part...)
	}
	return rows, nil
}

// CreateSimilarityBatch 创建查重批次。
func (r *Repo) CreateSimilarityBatch(ctx context.Context, row *OjContestSimilarityBatch) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// CreateSimilarityRuns 批量创建内部 run。
func (r *Repo) CreateSimilarityRuns(ctx context.Context, rows []OjContestSimilarityRun) error {
	if len(rows) == 0 {
		return nil
	}
	for _, batch := range paging.Chunk(rows, 1000) {
		if err := r.db.WithContext(ctx).Create(&batch).Error; err != nil {
			return err
		}
	}
	return nil
}

// SaveSimilarityBatch 保存批次。
func (r *Repo) SaveSimilarityBatch(ctx context.Context, row *OjContestSimilarityBatch) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// SaveSimilarityRun 保存内部 run。
func (r *Repo) SaveSimilarityRun(ctx context.Context, row *OjContestSimilarityRun) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// FindSimilarityBatchById 按主键查批次。
func (r *Repo) FindSimilarityBatchById(ctx context.Context, id uint64) (*OjContestSimilarityBatch, error) {
	var row OjContestSimilarityBatch
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// FindLatestSimilarityBatch 竞赛最新批次。
func (r *Repo) FindLatestSimilarityBatch(ctx context.Context, contestId uint64) (*OjContestSimilarityBatch, error) {
	var row OjContestSimilarityBatch
	err := r.db.WithContext(ctx).
		Where("contest_id = ?", contestId).
		Order("id DESC").
		First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// ListRecentSimilarityBatches 近期批次（历史切换）。
func (r *Repo) ListRecentSimilarityBatches(ctx context.Context, contestId uint64, limit int) ([]OjContestSimilarityBatch, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	var rows []OjContestSimilarityBatch
	err := r.db.WithContext(ctx).
		Where("contest_id = ?", contestId).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// ListSimilarityRunsByBatch 列出批次下全部 run。
func (r *Repo) ListSimilarityRunsByBatch(ctx context.Context, batchId uint64) ([]OjContestSimilarityRun, error) {
	var rows []OjContestSimilarityRun
	err := r.db.WithContext(ctx).
		Where("batch_id = ?", batchId).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

// FindSimilarityRun 按批次+题+语言定位 run。
func (r *Repo) FindSimilarityRun(ctx context.Context, batchId, problemId uint64, language string) (*OjContestSimilarityRun, error) {
	var row OjContestSimilarityRun
	err := r.db.WithContext(ctx).
		Where("batch_id = ? AND problem_id = ? AND language = ?", batchId, problemId, strings.TrimSpace(language)).
		First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// MapSubmissionUserIds 按提交 ID 批量取 user_id（查重报告组装用）。
func (r *Repo) MapSubmissionUserIds(ctx context.Context, ids []uint64) (map[uint64]uint64, error) {
	out := make(map[uint64]uint64, len(ids))
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return out, nil
	}
	type row struct {
		Id     uint64
		UserId uint64
	}
	for _, batch := range paging.Chunk(ids, paging.InSize) {
		var rows []row
		if err := r.db.WithContext(ctx).Table("oj_submission").
			Select("id, user_id").
			Where("id IN ?", batch).
			Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, x := range rows {
			out[x.Id] = x.UserId
		}
	}
	return out, nil
}
