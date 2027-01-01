package repo

import (
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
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
				contestId, model.SubmitKindFormal, model.SubmissionDone, model.VerdictAC)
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
	if err := paging.SafeIn(problemIds, func(batch []uint64) error {
		var part []FormalACSubmission
		if err := base().Where("problem_id IN ?", batch).
			Order("created_at DESC").
			Find(&part).Error; err != nil {
			return err
		}
		rows = append(rows, part...)
		return nil
	}); err != nil {
		return nil, err
	}
	return rows, nil
}

// FindSimilarityBatchById 按主键查批次。
func (r *Repo) FindSimilarityBatchById(ctx context.Context, id uint64) (*model.OjContestSimilarityBatch, error) {
	var row model.OjContestSimilarityBatch
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// FindLatestSimilarityBatch 竞赛最新批次。
func (r *Repo) FindLatestSimilarityBatch(ctx context.Context, contestId uint64) (*model.OjContestSimilarityBatch, error) {
	var row model.OjContestSimilarityBatch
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
func (r *Repo) ListRecentSimilarityBatches(ctx context.Context, contestId uint64, limit int) ([]model.OjContestSimilarityBatch, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	var rows []model.OjContestSimilarityBatch
	err := r.db.WithContext(ctx).
		Where("contest_id = ?", contestId).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// ListSimilarityRunsByBatch 列出批次下全部 run。
func (r *Repo) ListSimilarityRunsByBatch(ctx context.Context, batchId uint64) ([]model.OjContestSimilarityRun, error) {
	var rows []model.OjContestSimilarityRun
	err := r.db.WithContext(ctx).
		Where("batch_id = ?", batchId).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

// FindSimilarityRun 按批次+题+语言定位 run。
func (r *Repo) FindSimilarityRun(ctx context.Context, batchId, problemId uint64, language string) (*model.OjContestSimilarityRun, error) {
	var row model.OjContestSimilarityRun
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
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var rows []row
		if err := r.db.WithContext(ctx).Table("oj_submission").
			Select("id, user_id").
			Where("id IN ?", batch).
			Find(&rows).Error; err != nil {
			return err
		}
		for _, x := range rows {
			out[x.Id] = x.UserId
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}
