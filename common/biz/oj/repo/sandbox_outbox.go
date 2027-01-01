package repo

import (
	"context"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"gorm.io/gorm"
)

func (r *Repo) activeSandboxAttempt(db *gorm.DB, sub *model.OjSubmission) *gorm.DB {
	return db.Model(&model.OjSubmission{}).Where("id = ? AND status = ? AND judge_attempt = ? AND judge_lease_generation = ? AND judge_lease_until > clock_timestamp()", sub.Id, model.SubmissionJudging, sub.JudgeAttempt, sub.JudgeLeaseGeneration)
}

// SaveSandboxRequest persists the immutable payload before broker publication.
func (r *Repo) SaveSandboxRequest(ctx context.Context, sub *model.OjSubmission, job string, payload []byte) (bool, error) {
	q := r.activeSandboxAttempt(r.db.WithContext(ctx), sub).Where("sandbox_job_id IS NULL").
		Updates(map[string]any{"sandbox_job_id": job, "sandbox_request": payload})
	return q.RowsAffected == 1, q.Error
}

// SaveSandboxResult accepts just the first delivery for the active job.
// A broker ACK is issued after this write succeeds.
func (r *Repo) SaveSandboxResult(ctx context.Context, job string, result []byte) error {
	return r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Where("sandbox_job_id = ? AND status = ? AND sandbox_result IS NULL", job, model.SubmissionJudging).
		Updates(map[string]any{"sandbox_result": result}).Error
}

func (r *Repo) ReadSandboxResult(ctx context.Context, sub *model.OjSubmission) ([]byte, error) {
	var row model.OjSubmission
	err := r.activeSandboxAttempt(r.db.WithContext(ctx), sub).Select("sandbox_result").Take(&row).Error
	return row.SandboxResult, err
}

// RetrySandboxAttempt resets the dispatch intent while preserving the submission
// time. Existing administrator rejudge clears the dead letter and retry budget.
func (r *Repo) RetrySandboxAttempt(ctx context.Context, sub *model.OjSubmission, message string) (bool, error) {
	failures := sub.SandboxFailures + 1
	dead := failures >= 5
	fields := map[string]any{"status": model.SubmissionPending, "verdict": model.VerdictPending,
		"sandbox_failures": failures, "sandbox_dead_letter": dead, "sandbox_job_id": nil,
		"sandbox_request": nil, "sandbox_result": nil, "judge_lease_until": nil,
		"sandbox_retry_at": gorm.Expr("clock_timestamp() + (? * interval '1 millisecond')", (time.Second << failures).Milliseconds()),
		"judge_message":    message}
	if dead {
		fields["status"], fields["verdict"], fields["sandbox_retry_at"] = model.SubmissionDone, model.VerdictSE, nil
	}
	q := r.activeSandboxAttempt(r.db.WithContext(ctx), sub).Updates(fields)
	return dead && q.RowsAffected == 1, q.Error
}
