//go:build integration

package repo

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestSimilarityOutbox(t *testing.T) {
	ctx := t.Context()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("make test-db")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := gorm.Open(postgres.Open(dsn))
	must(err)
	pool, err := db.DB()
	must(err)
	defer pool.Close()
	var database string
	must(db.Raw("SELECT current_database()").Scan(&database).Error)
	if !strings.HasPrefix(database, "acoj_queue_test_") {
		t.Fatal("use make test-db to isolate dispatcher claims")
	}
	repo := NewRepo(db)
	key := uuid.NewString()
	batch := model.OjContestSimilarityBatch{RequestId: &key, CreatedBy: 42, ContestId: 1, RequestDigest: "same"}
	runs := []model.OjContestSimilarityRun{{ContestId: 1, SourceDir: "snapshot"}}
	invalid := batch
	if _, err := repo.EnqueueSimilarity(ctx, &invalid, []model.OjContestSimilarityRun{{SourceDir: "ok"}, {}}); err == nil {
		t.Fatal("accepted incomplete snapshot")
	}
	if b, err := repo.SimilarityRequest(ctx, 42, key, "same"); err != nil || b != nil {
		t.Fatal("rolled-back request still visible", err)
	}
	var wg sync.WaitGroup
	ids := make(chan uint64, 8)
	for range 8 {
		wg.Go(func() {
			b := batch
			_, err := repo.EnqueueSimilarity(ctx, &b, append([]model.OjContestSimilarityRun(nil), runs...))
			if err != nil {
				t.Error(err)
				return
			}
			ids <- b.Id
		})
	}
	wg.Wait()
	close(ids)
	id := <-ids
	for other := range ids {
		if id != other {
			t.Fatal("duplicate batch")
		}
	}
	if id == 0 {
		t.Fatal("no batch")
	}
	batch.RequestDigest = "changed"
	if _, err := repo.EnqueueSimilarity(ctx, &batch, runs); err == nil {
		t.Fatal("conflicting request accepted")
	}
	claim := func() *model.OjContestSimilarityRun {
		t.Helper()
		v, err := repo.ClaimSimilarity(ctx)
		must(err)
		if v == nil {
			t.Fatal("missing claim")
		}
		return v
	}
	old := claim()
	v, err := repo.ClaimSimilarity(ctx)
	must(err)
	if v != nil {
		t.Fatal("concurrent claim")
	}
	expire := func() {
		must(db.Model(&model.OjContestSimilarityRun{}).Where("batch_id = ?", id).Update("due_at", time.Now().Add(-time.Minute)).Error)
	}
	expire()
	v = claim()
	if old.JobId != v.JobId {
		t.Fatal("ambiguous publish changed id")
	}
	must(repo.SimilarityPublished(ctx, *v))
	expire()
	if next, err := repo.ClaimSimilarity(ctx); err != nil || next != nil {
		t.Fatal("result timeout bypassed backoff", err)
	}
	expire()
	v = claim()
	if v.JobId == old.JobId {
		t.Fatal("expired result not fenced")
	}
	for {
		must(repo.FailSimilarity(ctx, *v, "injected failure"))
		if v.Attempts == maxSimilarityAttempts {
			break
		}
		expire()
		v = claim()
	}
	if job, err := repo.ClaimSimilarity(ctx); err != nil || job != nil {
		t.Fatal("dead letter automatically retried", err)
	}
	letters, err := repo.SimilarityDeadLetters(ctx, id)
	must(err)
	if len(letters) != 1 || letters[0].JobId != v.JobId {
		t.Fatal("missing dead letter")
	}
	if _, err := repo.RetrySimilarity(ctx, 2, v.JobId); err == nil {
		t.Fatal("wrong contest")
	}
	_, err = repo.RetrySimilarity(ctx, 1, v.JobId)
	must(err)
	if _, err := repo.RetrySimilarity(ctx, 1, v.JobId); err == nil {
		t.Fatal("duplicate retry")
	}
	fresh := claim()
	if fresh.JobId == v.JobId || fresh.Attempts != 1 {
		t.Fatal("invalid retry generation")
	}
	must(repo.FinishSimilarity(ctx, *old))
	fresh.PairCount = 7
	must(repo.FinishSimilarity(ctx, *fresh))
	must(repo.FinishSimilarity(ctx, *fresh))
	b, err := repo.FindSimilarityBatchById(ctx, id)
	must(err)
	if b.PairCount != 7 || b.RunDone != 1 || b.RunFailed != 0 {
		t.Fatalf("bad aggregate %+v", b)
	}
}
