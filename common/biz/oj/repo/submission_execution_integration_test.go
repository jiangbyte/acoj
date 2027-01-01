//go:build integration

package repo

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRecoverJudgeLeaseAndCommitOnce(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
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
	ctx := context.Background()
	// The temporary tables shadow the deployed tables on a pinned connection.
	err = db.Connection(func(conn *gorm.DB) error {
		conn = conn.Session(&gorm.Session{NewDB: true})
		for _, table := range []string{"oj_submission", "oj_submission_case", "oj_problem"} {
			if err := conn.Exec("CREATE TEMP TABLE " + table + " (LIKE public." + table + " INCLUDING DEFAULTS INCLUDING IDENTITY)").Error; err != nil {
				return err
			}
		}
		if err := conn.Create(&model.OjProblem{Id: 1, ProblemKey: "lease_test"}).Error; err != nil {
			return err
		}
		if err := conn.Create(&model.OjSubmission{Id: 1, ProblemId: 1, Status: model.SubmissionPending}).Error; err != nil {
			return err
		}
		repo := NewRepo(conn)
		old, err := repo.ClaimPendingSubmission(ctx, time.Minute)
		if err != nil || old == nil {
			t.Fatalf("claim: %+v, %v", old, err)
		}
		if next, err := repo.ClaimPendingSubmission(ctx, time.Minute); err != nil || next != nil {
			t.Fatalf("active lease was not respected: %+v, %v", next, err)
		}
		if err := conn.Model(old).Update("judge_lease_until", time.Now().Add(-time.Minute)).Error; err != nil {
			return err
		}
		active, err := repo.ClaimPendingSubmission(ctx, time.Minute)
		if err != nil || active == nil || active.JudgeAttempt != old.JudgeAttempt+1 {
			t.Fatalf("reclaim: %+v, %v", active, err)
		}
		if renewed, err := repo.RenewSubmissionLease(ctx, old, time.Minute); err != nil || renewed {
			t.Fatalf("superseded attempt renewed its lease: %v, %v", renewed, err)
		}
		if renewed, err := repo.RenewSubmissionLease(ctx, active, time.Minute); err != nil || !renewed {
			t.Fatalf("active lease renewal failed: %v, %v", renewed, err)
		}

		old.Verdict, active.Verdict = model.VerdictWA, model.VerdictAC
		if err := repo.CompleteSubmissionAttempt(ctx, old, nil); err != nil {
			return err
		}
		if err := repo.CompleteSubmissionAttempt(ctx, active, []model.OjSubmissionCase{{CaseKey: strings.Repeat("x", 65)}}); err == nil {
			t.Fatal("oversized case key should roll back the result transaction")
		}
		var afterRollback model.OjSubmission
		if err := conn.First(&afterRollback, 1).Error; err != nil {
			return err
		}
		if afterRollback.Status != model.SubmissionJudging || afterRollback.JudgeLeaseUntil == nil {
			t.Fatalf("failure committed part of the result: %+v", afterRollback)
		}

		for range 2 {
			if err := repo.CompleteSubmissionAttempt(ctx, active, []model.OjSubmissionCase{{CaseKey: "1", Verdict: model.VerdictAC}}); err != nil {
				return err
			}
		}
		var sub model.OjSubmission
		var problem model.OjProblem
		if err := conn.First(&sub, 1).Error; err != nil {
			return err
		}
		if err := conn.First(&problem, 1).Error; err != nil {
			return err
		}
		cases, err := repo.ListSubmissionCases(ctx, 1)
		if err != nil || len(cases) != 1 || sub.Verdict != model.VerdictAC || problem.AcceptCount != 1 {
			t.Fatalf("non-idempotent result: verdict=%s cases=%d accept=%d err=%v", sub.Verdict, len(cases), problem.AcceptCount, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSubmissionRequestUniqueness(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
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
	ctx := context.Background()
	if err := db.Connection(func(conn *gorm.DB) error {
		conn = conn.Session(&gorm.Session{NewDB: true})
		for _, schema := range []string{
			"CREATE TEMP TABLE oj_submission (LIKE public.oj_submission INCLUDING ALL)",
			"CREATE TEMP TABLE oj_problem (LIKE public.oj_problem INCLUDING ALL)",
		} {
			if err := conn.Exec(schema).Error; err != nil {
				return err
			}
		}
		problem := model.OjProblem{Id: 7, ProblemKey: "request-test"}
		if err := conn.Create(&problem).Error; err != nil {
			return err
		}
		repo := NewRepo(conn)
		key := "same-request"
		first := model.OjSubmission{UserId: 1, ProblemId: problem.Id, RequestId: &key, RequestDigest: "same"}
		second := first
		if err := repo.CreateSubmission(ctx, &first); err != nil {
			return err
		}
		if err := repo.CreateSubmission(ctx, &second); err != nil {
			return err
		}
		if first.Id != second.Id {
			t.Fatalf("duplicate submission: %d and %d", first.Id, second.Id)
		}
		if err := conn.First(&problem, problem.Id).Error; err != nil {
			return err
		}
		if problem.SubmitCount != 1 {
			t.Fatalf("duplicate changed statistics: %d", problem.SubmitCount)
		}
		_, err := repo.FindSubmissionRequest(ctx, first.UserId, key, "different")
		if err == nil {
			t.Fatal("different payload accepted under the same key")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
