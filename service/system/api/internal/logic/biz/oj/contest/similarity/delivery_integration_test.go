//go:build integration

package similarity

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	oj "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/similarity"
	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"github.com/nats-io/nats.go"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestSimilarityReplay(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	root := os.Getenv("SIMILARITY_SUBMISSION_ROOT")
	if root == "" || os.Getenv("TEST_POSTGRES_DSN") == "" {
		t.Skip("make test-db")
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("TEST_POSTGRES_DSN")))
	must(err)
	pool, err := db.DB()
	must(err)
	defer pool.Close()
	var database string
	must(db.Raw("SELECT current_database()").Scan(&database).Error)
	if !strings.HasPrefix(database, "acoj_queue_test_") {
		t.Fatal("use make test-db to isolate dispatcher claims")
	}
	repo := oj.NewRepo(db)
	cfg := similarity.Config{NatsUrl: "nats://127.0.0.1:14222", Username: "admin", Password: "infra123!"}
	c, err := similarity.NewClient(cfg)
	must(err)
	defer c.Close()
	s := &delivery{repo: repo, client: c, outputRoot: filepath.Join(filepath.Dir(root), "similarity-outputs"), resultRoot: t.TempDir()}
	snapshot := uuid.NewString()
	defer os.RemoveAll(filepath.Join(root, snapshot))
	for _, id := range []string{"1", "2"} {
		dir := filepath.Join(root, snapshot, id)
		must(os.MkdirAll(dir, 0755))
		must(os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main(){ x := 1; y := 2; z := x+y; println(z) }"), 0644))
	}
	b := oj.OjContestSimilarityBatch{ContestId: 1, Threshold: 0.3}
	_, err = repo.EnqueueSimilarity(ctx, &b, []oj.OjContestSimilarityRun{{ContestId: 1, Language: "go", ProblemId: 1, SourceDir: snapshot}})
	must(err)
	run, err := repo.ClaimSimilarity(ctx)
	must(err)
	if run == nil || run.BatchId != b.Id {
		t.Fatal("missing dispatch intent")
	}
	nc, err := nats.Connect(cfg.NatsUrl, nats.UserInfo(cfg.Username, cfg.Password))
	must(err)
	defer nc.Close()
	js, err := nc.JetStream()
	must(err)
	stream, err := js.StreamNameBySubject("similarity.tasks.result")
	must(err)
	durable := "test_" + snapshot
	defer js.DeleteConsumer(stream, durable)
	must(dispatch(ctx, s, *run))
	// First replica fails before committing the result, then loses its connection.
	first, stop := context.WithCancel(ctx)
	defer stop()
	seen := false
	err = c.ReplayResults(first, durable, func(_ context.Context, res *pb.TaskResult) error {
		if res.TaskId != run.JobId {
			return nil
		}
		seen = true
		stop()
		return errors.New("injected commit failure")
	})
	if !seen {
		t.Fatalf("first delivery: %v", err)
	}
	c.Close()
	next, err := similarity.NewClient(cfg)
	must(err)
	defer next.Close()
	done := make(chan error, 1)
	replay, finish := context.WithCancel(ctx)
	defer finish()
	go func() {
		done <- next.ReplayResults(replay, durable, func(ctx context.Context, res *pb.TaskResult) error {
			if res.TaskId != run.JobId {
				return nil
			}
			if err := applyResult(ctx, s, res); err != nil {
				return err
			}
			return applyResult(ctx, s, res)
		})
	}()
	for {
		select {
		case err := <-done:
			t.Fatalf("consumer stopped: %v", err)
		case <-ctx.Done():
			t.Fatal("replay timeout")
		case <-time.After(100 * time.Millisecond):
			current, err := repo.FindSimilarityBatchById(ctx, b.Id)
			must(err)
			info, err := js.ConsumerInfo(stream, durable)
			must(err)
			if current.RunFailed > 0 {
				t.Fatal("replay failed")
			}
			if current.RunDone == 1 && info.NumAckPending == 0 {
				if current.PairCount < 1 || current.Status != oj.SimilarityStatusDone {
					t.Fatalf("bad aggregate %+v", current)
				}
				t.Logf("committed once after restart, pairs=%d", current.PairCount)
				finish()
				<-done
				return
			}
		}
	}
}
