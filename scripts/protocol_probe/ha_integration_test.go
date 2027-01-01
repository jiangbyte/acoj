//go:build integration

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	oj "github.com/jiangbyte/acoj/common/biz/oj"
	schema "github.com/jiangbyte/acoj/deploy/sql"
	"github.com/nats-io/nats.go"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// A separate project and random ports keep fault injection off the dev stack.
// The test orchestrates promotion explicitly after fencing the old primary.
func TestReplicatedOutbox(t *testing.T) {
	if os.Getenv("ACOJ_HA_TEST") != "1" {
		t.Skip("make test-ha")
	}
	project := "acoj-ha-test-" + uuid.NewString()
	password := uuid.NewString()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	compose := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("docker", append([]string{"compose", "-p", project, "-f", "../../compose/test-ha.yml"}, args...)...)
		cmd.Env = append(os.Environ(), "HA_PASSWORD="+password)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("compose %v: %s: %v", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	defer compose("down", "-v", "--timeout", "1")
	compose("up", "-d", "--pull", "never", "--wait", "--wait-timeout", "55")
	open := func(service string) *gorm.DB {
		addr := compose("port", service, "5432")
		db, err := gorm.Open(postgres.Open("postgres://acoj:" + password + "@" + addr + "/acoj?sslmode=disable&connect_timeout=3"))
		must(err)
		pool, err := db.DB()
		must(err)
		t.Cleanup(func() { pool.Close() })
		return db
	}
	primary, standby := open("primary"), open("standby")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Second)
	defer cancel()
	primary = primary.WithContext(ctx)
	standby = standby.WithContext(ctx)
	must(schema.Migrate(ctx, primary))
	must(primary.Exec("ALTER SYSTEM SET synchronous_standby_names = 'standby'").Error)
	must(primary.Exec("ALTER SYSTEM SET synchronous_commit = 'remote_apply'").Error)
	must(primary.Exec("SELECT pg_reload_conf()").Error)
	until := func(check func() bool) {
		t.Helper()
		for !check() {
			select {
			case <-ctx.Done():
				t.Fatal("timeout waiting for quorum")
			case <-time.After(100 * time.Millisecond):
			}
		}
	}
	until(func() bool {
		var ok bool
		must(primary.Raw("SELECT current_setting('synchronous_commit') = 'remote_apply' AND EXISTS (SELECT 1 FROM pg_stat_replication WHERE sync_state = 'sync' AND application_name='standby')").Scan(&ok).Error)
		return ok
	})
	var urls []string
	for _, id := range []string{"n1", "n2", "n3"} {
		urls = append(urls, "nats://"+compose("port", id, "4222"))
	}
	connect := func() *nats.Conn {
		nc, err := nats.Connect(strings.Join(urls, ","), nats.IgnoreDiscoveredServers(), nats.ReconnectWait(100*time.Millisecond))
		must(err)
		t.Cleanup(nc.Close)
		return nc
	}
	js, err := connect().JetStream(nats.MaxWait(2 * time.Second))
	must(err)
	const stream = "OUTBOX"
	until(func() bool {
		_, err := js.AddStream(&nats.StreamConfig{Name: stream, Subjects: []string{"test.jobs"}, Replicas: 3, Storage: nats.FileStorage})
		return err == nil
	})
	repo := oj.NewRepo(primary)
	accepted := map[string]string{}
	for i := range 32 {
		key := fmt.Sprintf("ha-%d", i)
		b := oj.OjContestSimilarityBatch{ContestId: 1, RequestId: &key, CreatedBy: 1}
		runs := []oj.OjContestSimilarityRun{{SourceDir: key, ContestId: 1, Language: "go"}}
		created, err := repo.EnqueueSimilarity(ctx, &b, runs)
		must(err)
		if !created {
			t.Fatal("unexpected duplicate")
		}
		id := runs[0].JobId
		_, err = js.Publish("test.jobs", []byte(id), nats.MsgId(id))
		must(err)
		accepted[id] = key
	}
	sandboxIDs := make(map[uint64]string, 32)
	for i := range 32 {
		submission := oj.OjSubmission{ProblemId: 1, RequestDigest: fmt.Sprintf("sandbox-%d", i)}
		must(primary.Create(&submission).Error)
		active, err := repo.ClaimPendingSubmission(ctx, 2*time.Minute)
		must(err)
		if active == nil || active.Id != submission.Id {
			t.Fatal("sandbox claim missing")
		}
		id := uuid.NewString()
		saved, err := repo.SaveSandboxRequest(ctx, active, id, []byte("sandbox request"))
		must(err)
		if !saved {
			t.Fatal("sandbox outbox missing")
		}
		must(repo.SaveSandboxResult(ctx, id, []byte("sandbox result")))
		sandboxIDs[submission.Id] = id
	}
	info, err := js.StreamInfo(stream)
	must(err)
	leader := info.Cluster.Leader
	if leader != "n1" && leader != "n2" && leader != "n3" {
		t.Fatal("invalid leader")
	}
	start := time.Now()
	compose("kill", "-s", "SIGKILL", "primary", leader)
	var promoted bool
	must(standby.Raw("SELECT pg_promote(true, 20)").Scan(&promoted).Error)
	if !promoted {
		t.Fatal("promotion failed")
	}
	js, err = connect().JetStream(nats.MaxWait(time.Second))
	must(err)
	until(func() bool {
		_, err := js.Publish("test.jobs", []byte("post-failover"), nats.MsgId("post-failover"))
		return err == nil
	})
	recovered := oj.NewRepo(standby)
	b := oj.OjContestSimilarityBatch{ContestId: 1, CreatedBy: 1}
	_, err = recovered.EnqueueSimilarity(ctx, &b, []oj.OjContestSimilarityRun{{SourceDir: "post-failover", ContestId: 1}})
	must(err)
	claimed, err := recovered.ClaimSimilarity(ctx)
	must(err)
	if claimed == nil {
		t.Fatal("no schedulable work")
	}
	elapsed := time.Since(start)
	budget := 60 * time.Second
	if raw := os.Getenv("HA_RECOVERY_TARGET"); raw != "" {
		budget, err = time.ParseDuration(raw)
		must(err)
	}
	if elapsed > budget {
		t.Fatalf("recovery took %s", elapsed)
	}
	for seq := uint64(1); seq <= 32; seq++ {
		msg, err := js.GetMsg(stream, seq)
		must(err)
		id := string(msg.Data)
		key, ok := accepted[id]
		if !ok {
			t.Fatalf("unexpected job %s", id)
		}
		run, err := recovered.SimilarityJob(ctx, id)
		must(err)
		if run == nil || run.SourceDir != key {
			t.Fatalf("lost job %s", id)
		}
		prev, err := recovered.SimilarityRequest(ctx, 1, key, "")
		must(err)
		if prev == nil || prev.Id != run.BatchId {
			t.Fatalf("lost request %s", key)
		}
		delete(accepted, id)
	}
	if len(accepted) != 0 {
		t.Fatal("lost accepted jobs")
	}
	for id, job := range sandboxIDs {
		submission, err := recovered.FindSubmission(ctx, id)
		must(err)
		if submission == nil || submission.SandboxJobId == nil || *submission.SandboxJobId != job || string(submission.SandboxRequest) != "sandbox request" || string(submission.SandboxResult) != "sandbox result" {
			t.Fatalf("sandbox state lost for %d", id)
		}
	}
	t.Logf("primary + %s stopped, promotion, new publish, enqueue and claim in %v; 32/32 request IDs, outbox rows and broker messages recovered, plus 32/32 Sandbox requests and inbox results", leader, elapsed)
}
