//go:build integration

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	oj "github.com/jiangbyte/acoj/common/biz/oj"
	schema "github.com/jiangbyte/acoj/deploy/sql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPatroniAutomaticPromotion(t *testing.T) {
	if os.Getenv("ACOJ_TEST_PATRONI") != "1" {
		t.Skip("make test-patroni")
	}
	suite, cancel := context.WithTimeout(t.Context(), 145*time.Second)
	defer cancel()
	project := "acoj-patroni-" + uuid.NewString()
	password := uuid.NewString()
	command := func(ctx context.Context, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "docker", append([]string{"compose", "-p", project, "-f", "../../deploy/ha/patroni.test.yml"}, args...)...)
		cmd.Env = append(os.Environ(), "HA_PASSWORD="+password)
		data, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("compose %v: %w: %s", args, err, data)
		}
		return strings.TrimSpace(string(data)), nil
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		ctx, done := context.WithTimeout(context.Background(), 15*time.Second)
		defer done()
		if t.Failed() {
			logs, _ := command(ctx, "logs", "--tail", "20")
			t.Log(logs)
		}
		_, err := command(ctx, "down", "-v", "--timeout", "1")
		if err != nil {
			t.Error(err)
		}
	})
	_, err := command(suite, "up", "-d", "--pull", "never")
	must(err)
	names := []string{"pg1", "pg2", "pg3"}
	var addresses []string
	api := make(map[string]string)
	for _, name := range names {
		addr, err := command(suite, "port", name, "5432")
		must(err)
		addresses = append(addresses, addr)
		endpoint, err := command(suite, "port", name, "8008")
		must(err)
		api[name] = "http://" + endpoint + "/primary"
	}
	httpClient := &http.Client{Timeout: time.Second}
	leader := func() string {
		for _, name := range names {
			resp, err := httpClient.Get(api[name])
			if err != nil {
				continue
			}
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return name
			}
		}
		return ""
	}
	await := func(ctx context.Context, ready func() bool) {
		t.Helper()
		for !ready() {
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(250 * time.Millisecond):
			}
		}
	}
	var old string
	await(suite, func() bool { old = leader(); return old != "" })
	dsn := "postgres://postgres:" + password + "@" + strings.Join(addresses, ",") + "/postgres?sslmode=disable&target_session_attrs=read-write&connect_timeout=2"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	must(err)
	pool, err := db.DB()
	must(err)
	defer pool.Close()
	// Wait for a writable synchronous pair before running schema bootstrap.
	await(suite, func() bool {
		ctx, done := context.WithTimeout(suite, 3*time.Second)
		defer done()
		var ready bool
		err := db.WithContext(ctx).Raw("SELECT EXISTS(SELECT 1 FROM pg_stat_replication WHERE sync_state='sync')").Scan(&ready).Error
		return err == nil && ready
	})
	must(schema.Migrate(suite, db))
	repo := oj.NewRepo(db)
	for i := range 32 {
		key := fmt.Sprintf("patroni-%d", i)
		row := oj.OjContestSimilarityBatch{ContestId: 1, CreatedBy: 1, RequestId: &key}
		_, err := repo.EnqueueSimilarity(suite, &row, []oj.OjContestSimilarityRun{{SourceDir: key}})
		must(err)
	}
	// The database may mark a standby synchronous during the same HA
	// iteration which updates the DCS candidate set. Wait for both views.
	await(suite, func() bool {
		for _, name := range names {
			if name == old {
				continue
			}
			resp, err := httpClient.Get(strings.TrimSuffix(api[name], "/primary") + "/sync")
			if err != nil {
				continue
			}
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return true
			}
		}
		return false
	})
	start := time.Now()
	_, err = command(suite, "kill", "-s", "SIGKILL", old)
	must(err)
	budget := 60 * time.Second
	if value := os.Getenv("HA_RECOVERY_TARGET"); value != "" {
		budget, err = time.ParseDuration(value)
		must(err)
	}
	recovery, done := context.WithTimeout(suite, budget)
	defer done()
	var next string
	await(recovery, func() bool { next = leader(); return next != "" && next != old })
	await(recovery, func() bool {
		ctx, done := context.WithTimeout(recovery, 3*time.Second)
		defer done()
		// Do not treat promotion alone as recovery. Strict synchronous writes
		// are available only after another standby follows the new leader.
		var ready bool
		err := db.WithContext(ctx).Raw("SELECT NOT pg_is_in_recovery() AND EXISTS(SELECT 1 FROM pg_stat_replication WHERE sync_state='sync')").Scan(&ready).Error
		return err == nil && ready
	})
	newRequest := oj.OjContestSimilarityBatch{ContestId: 1, CreatedBy: 1}
	_, err = repo.EnqueueSimilarity(recovery, &newRequest, []oj.OjContestSimilarityRun{{SourceDir: "after-fault"}})
	must(err)
	for i := range 32 {
		key := fmt.Sprintf("patroni-%d", i)
		found, err := repo.SimilarityRequest(recovery, 1, key, "")
		must(err)
		if found == nil {
			t.Fatalf("acknowledged request missing: %s", key)
		}
	}
	t.Logf("automatic promotion %s -> %s, new synchronous write and all 32 previous requests visible after %s", old, next, time.Since(start))
}
