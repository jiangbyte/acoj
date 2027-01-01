package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/paging"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ClaimPendingSubmission leases a new submission or reclaims one whose judge exited.
// The transaction locks one submission only and skips rows claimed by other dispatchers.
func (r *Repo) ClaimPendingSubmission(ctx context.Context, lease time.Duration) (*model.OjSubmission, error) {
	var submission model.OjSubmission
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var now time.Time
		if err := tx.Raw("SELECT CURRENT_TIMESTAMP").Scan(&now).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("(status = ? AND (sandbox_retry_at IS NULL OR sandbox_retry_at <= ?)) OR (status = ? AND (judge_lease_until IS NULL OR judge_lease_until <= ?))", model.SubmissionPending, now, model.SubmissionJudging, now).
			Order("id ASC").First(&submission).Error; err != nil {
			return err
		}
		until := now.Add(lease)
		submission.Status = model.SubmissionJudging
		submission.JudgeLeaseGeneration++
		if submission.SandboxJobId == nil {
			submission.JudgeAttempt++
		}
		submission.JudgeLeaseUntil = &until
		return tx.Model(&submission).Updates(map[string]any{
			"status": submission.Status, "verdict": model.VerdictPending,
			"judge_attempt": submission.JudgeAttempt, "judge_lease_until": until,
			"judge_lease_generation": submission.JudgeLeaseGeneration,
		}).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &submission, nil
}

// RenewSubmissionLease extends the active attempt using the database clock.
func (r *Repo) RenewSubmissionLease(ctx context.Context, sub *model.OjSubmission, lease time.Duration) (bool, error) {
	result := r.activeSandboxAttempt(r.db.WithContext(ctx), sub).
		Updates(map[string]any{"judge_lease_until": gorm.Expr("clock_timestamp() + (? * interval '1 millisecond')", lease.Milliseconds())})
	return result.RowsAffected == 1, result.Error
}

// CompleteSubmissionAttempt commits a result and its side effects only for the
// current leased attempt. An expired or superseded result has no side effects.
func (r *Repo) CompleteSubmissionAttempt(ctx context.Context, sub *model.OjSubmission, cases []model.OjSubmissionCase) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := r.activeSandboxAttempt(tx, sub).
			Updates(map[string]any{
				"status": model.SubmissionDone, "verdict": sub.Verdict, "judge_message": sub.JudgeMessage,
				"time_ms": sub.TimeMs, "memory_kb": sub.MemoryKb, "pass_count": sub.PassCount,
				"total_count": sub.TotalCount, "judge_lease_until": nil,
				"sandbox_request": nil, "sandbox_result": nil, "sandbox_job_id": nil,
			})
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		if err := tx.Where("submission_id = ?", sub.Id).Delete(&model.OjSubmissionCase{}).Error; err != nil {
			return err
		}
		if len(cases) > 0 {
			for i := range cases {
				cases[i].SubmissionId = sub.Id
			}
			if err := tx.CreateInBatches(&cases, paging.WriteSize).Error; err != nil {
				return err
			}
		}
		if sub.Verdict == model.VerdictAC && sub.SubmitKind == model.SubmitKindFormal && sub.ContestId == 0 {
			return tx.Model(&model.OjProblem{}).Where("id = ?", sub.ProblemId).
				Updates(map[string]any{"accept_count": gorm.Expr("accept_count + 1")}).Error
		}
		return nil
	})
}
