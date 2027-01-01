package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxSimilarityAttempts = 5

func (r *Repo) SimilarityRequest(ctx context.Context, user uint64, key, digest string) (*model.OjContestSimilarityBatch, error) {
	var b model.OjContestSimilarityBatch
	err := r.db.WithContext(ctx).Where("created_by = ? AND request_id = ?", user, key).Take(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if b.RequestDigest != digest {
		return nil, errorx.New(409, "请求 ID 已用于其他查重参数")
	}
	return &b, nil
}

// EnqueueSimilarity commits the request and every dispatch intent together.
func (r *Repo) EnqueueSimilarity(ctx context.Context, b *model.OjContestSimilarityBatch, runs []model.OjContestSimilarityRun) (bool, error) {
	if len(runs) == 0 {
		return false, errors.New("empty similarity batch")
	}
	b.RunTotal = int64(len(runs))
	created := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "created_by"}, {Name: "request_id"}}, DoNothing: true}).Create(b)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			prev, err := NewRepo(tx).SimilarityRequest(ctx, b.CreatedBy, *b.RequestId, b.RequestDigest)
			if err != nil {
				return err
			}
			if prev == nil {
				return gorm.ErrRecordNotFound
			}
			*b = *prev
			return nil
		}
		created = true
		now := time.Now()
		for i := range runs {
			if runs[i].SourceDir == "" {
				return errors.New("missing source snapshot")
			}
			runs[i].BatchId = b.Id
			runs[i].JobId = uuid.NewString()
			runs[i].DueAt = &now
		}
		return tx.CreateInBatches(&runs, paging.WriteSize).Error
	})
	return created, err
}

func (r *Repo) SimilarityJob(ctx context.Context, id string) (*model.OjContestSimilarityRun, error) {
	var run model.OjContestSimilarityRun
	q := r.db.WithContext(ctx).Where("job_id = ? AND source_dir <> '' AND due_at IS NOT NULL", id).Limit(1).Find(&run)
	if q.Error != nil || q.RowsAffected == 0 {
		return nil, q.Error
	}
	return &run, nil
}

// An expired publish lease reuses the same NATS id. An expired result
// deadline rotates it so late results cannot overwrite a newer attempt.
func (r *Repo) ClaimSimilarity(ctx context.Context) (*model.OjContestSimilarityRun, error) {
	var run model.OjContestSimilarityRun
	expired := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("due_at <= CURRENT_TIMESTAMP").Order("due_at").Limit(1).Find(&run)
		if q.Error != nil || q.RowsAffected == 0 {
			return q.Error
		}
		if run.Status == model.SimilarityStatusRunning || run.Attempts >= maxSimilarityAttempts {
			expired = true
			return nil
		}
		run.Attempts++
		return tx.Model(&run).Updates(map[string]any{"attempts": run.Attempts, "due_at": gorm.Expr("CURRENT_TIMESTAMP + interval '8 seconds'")}).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if run.Id == 0 {
		return nil, nil
	}
	if expired {
		return nil, r.failSimilarity(ctx, run, "dispatch or result timeout", true)
	}
	return &run, nil
}

func (r *Repo) SimilarityPublished(ctx context.Context, run model.OjContestSimilarityRun) error {
	return r.db.WithContext(ctx).Model(&run).Where("job_id = ? AND attempts = ? AND status = ?", run.JobId, run.Attempts, model.SimilarityStatusPending).Updates(map[string]any{"status": model.SimilarityStatusRunning, "due_at": gorm.Expr("CURRENT_TIMESTAMP + interval '30 minutes'")}).Error
}

func (r *Repo) FailSimilarity(ctx context.Context, run model.OjContestSimilarityRun, reason string) error {
	return r.failSimilarity(ctx, run, reason, false)
}

func (r *Repo) failSimilarity(ctx context.Context, run model.OjContestSimilarityRun, reason string, timeout bool) error {
	return r.changeSimilarity(ctx, run, func(v *model.OjContestSimilarityRun) {
		if timeout && (v.Attempts != run.Attempts || v.Status != run.Status) {
			return
		}
		msg := []rune(reason)
		v.ErrorMessage = string(msg[:min(900, len(msg))])
		if v.Attempts >= maxSimilarityAttempts {
			v.Status = model.SimilarityStatusFailed
			v.DueAt = nil
			logx.Errorf("similarity dead letter batch=%d job=%s: %s", v.BatchId, v.JobId, v.ErrorMessage)
			return
		}
		v.JobId = uuid.NewString()
		v.Status = model.SimilarityStatusPending
		due := time.Now().Add(time.Second << v.Attempts)
		v.DueAt = &due
	})
}

func (r *Repo) FinishSimilarity(ctx context.Context, run model.OjContestSimilarityRun) error {
	return r.changeSimilarity(ctx, run, func(v *model.OjContestSimilarityRun) {
		v.Status = model.SimilarityStatusDone
		v.DueAt = nil
		v.ErrorMessage = ""
		v.ResultDir, v.SummaryJSON = run.ResultDir, run.SummaryJSON
		v.PairCount, v.MaxSimilarity = run.PairCount, run.MaxSimilarity
	})
}

func (r *Repo) RetrySimilarity(ctx context.Context, contest uint64, id string) (uint64, error) {
	var run model.OjContestSimilarityRun
	err := r.db.WithContext(ctx).Where("contest_id = ? AND job_id = ? AND status = ? AND source_dir <> ''", contest, id, model.SimilarityStatusFailed).Take(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, errorx.New(409, "死信不存在或已重试")
	}
	if err != nil {
		return 0, err
	}
	err = r.changeSimilarity(ctx, run, func(v *model.OjContestSimilarityRun) {
		now := time.Now()
		v.JobId, v.Status, v.DueAt, v.Attempts, v.ErrorMessage = uuid.NewString(), model.SimilarityStatusPending, &now, 0, ""
	})
	return run.BatchId, err
}

// Serialize only the short aggregate update. No filesystem or broker IO here.
func (r *Repo) changeSimilarity(ctx context.Context, expected model.OjContestSimilarityRun, change func(*model.OjContestSimilarityRun)) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var b model.OjContestSimilarityBatch
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&b, expected.BatchId).Error; err != nil {
			return err
		}
		var v model.OjContestSimilarityRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&v, expected.Id).Error; err != nil {
			return err
		}
		if v.JobId != expected.JobId || (v.DueAt == nil && expected.Status != model.SimilarityStatusFailed) {
			return nil
		}
		change(&v)
		if err := tx.Save(&v).Error; err != nil {
			return err
		}
		var rows []model.OjContestSimilarityRun
		if err := tx.Select("status", "pair_count", "max_similarity").Where("batch_id = ?", b.Id).Find(&rows).Error; err != nil {
			return err
		}
		b.RunDone, b.RunFailed, b.PairCount, b.MaxSimilarity = 0, 0, 0, 0
		for _, row := range rows {
			switch row.Status {
			case model.SimilarityStatusDone:
				b.RunDone++
				b.PairCount += row.PairCount
				b.MaxSimilarity = max(b.MaxSimilarity, row.MaxSimilarity)
			case model.SimilarityStatusFailed:
				b.RunFailed++
			}
		}
		b.Status = model.SimilarityStatusRunning
		if b.RunFailed == b.RunTotal {
			b.Status = model.SimilarityStatusFailed
		} else if b.RunFailed+b.RunDone == b.RunTotal {
			b.Status = model.SimilarityStatusDone
		}
		return tx.Save(&b).Error
	})
}

func (r *Repo) SimilarityDeadLetters(ctx context.Context, batch uint64) ([]model.OjContestSimilarityRun, error) {
	var rows []model.OjContestSimilarityRun
	err := r.db.WithContext(ctx).Select("job_id", "problem_id", "language", "attempts").
		Where("batch_id = ? AND status = ? AND source_dir <> ''", batch, model.SimilarityStatusFailed).Order("id").Find(&rows).Error
	return rows, err
}
