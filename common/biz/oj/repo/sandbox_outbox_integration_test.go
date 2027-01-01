//go:build integration

package repo

import (
	"os"
	"testing"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestSandboxOutbox(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("make test-db")
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx := t.Context()
	err = db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		conn = conn.Session(&gorm.Session{NewDB: true})
		if err := conn.Exec("CREATE TEMP TABLE oj_submission (LIKE public.oj_submission INCLUDING ALL)").Error; err != nil {
			return err
		}
		row := model.OjSubmission{ProblemId: 1, Status: model.SubmissionPending}
		if err := conn.Create(&row).Error; err != nil {
			return err
		}
		repo := NewRepo(conn)
		active, err := repo.ClaimPendingSubmission(ctx, time.Minute)
		if err != nil {
			return err
		}
		if active == nil {
			t.Fatal("missing submission")
		}
		saved, err := repo.SaveSandboxRequest(ctx, active, "persisted-job", []byte("request"))
		if err != nil || !saved {
			t.Fatalf("outbox save %v %v", saved, err)
		}
		if err := repo.SaveSandboxResult(ctx, "persisted-job", []byte("first")); err != nil {
			return err
		}
		if err := repo.SaveSandboxResult(ctx, "persisted-job", []byte("duplicate")); err != nil {
			return err
		}
		if err := conn.Model(&row).UpdateColumn("judge_lease_until", time.Now().Add(-time.Minute)).Error; err != nil {
			return err
		}
		resumed, err := repo.ClaimPendingSubmission(ctx, time.Minute)
		if err != nil {
			return err
		}
		if resumed == nil || resumed.JudgeAttempt != active.JudgeAttempt || resumed.SandboxJobId == nil || *resumed.SandboxJobId != "persisted-job" || string(resumed.SandboxResult) != "first" {
			t.Fatalf("outbox not replayed: %+v", resumed)
		}
		if renewed, err := repo.RenewSubmissionLease(ctx, active, time.Minute); err != nil || renewed {
			t.Fatalf("stale lease renewed: %v %v", renewed, err)
		}
		for i := 1; i <= 5; i++ {
			dead, err := repo.RetrySandboxAttempt(ctx, resumed, "injected failure")
			if err != nil {
				return err
			}
			if dead != (i == 5) {
				t.Fatalf("attempt %d dead=%v", i, dead)
			}
			if i == 5 {
				break
			}
			if err := conn.Model(&row).UpdateColumn("sandbox_retry_at", time.Now().Add(-time.Minute)).Error; err != nil {
				return err
			}
			resumed, err = repo.ClaimPendingSubmission(ctx, time.Minute)
			if err != nil {
				return err
			}
			if resumed == nil || resumed.SandboxJobId != nil {
				t.Fatal("invalid new attempt")
			}
		}
		if err := repo.ResetSubmissionForRejudge(ctx, row.Id); err != nil {
			return err
		}
		replay, err := repo.ClaimPendingSubmission(ctx, time.Minute)
		if err != nil {
			return err
		}
		if replay == nil || replay.SandboxDeadLetter || replay.SandboxFailures != 0 || replay.CreatedAt.Sub(row.CreatedAt).Abs() >= time.Millisecond {
			t.Fatal("invalid administrator retry")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
