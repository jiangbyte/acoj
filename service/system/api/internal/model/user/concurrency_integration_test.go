//go:build integration

package user

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func integrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestPasswordConditionalUpdateAndAuthVersion(t *testing.T) {
	db := integrationDB(t)
	repo := NewRepo(db)
	ctx := context.Background()
	row := &SysUser{
		OrgId: 1, Username: fmt.Sprintf("it_%d", time.Now().UnixNano()),
		PasswordHash: "old", Nickname: "integration", Status: 1,
		PasswordChangedAt: time.Now(), CreatedBy: 1, UpdatedBy: 1,
	}
	if err := repo.Create(ctx, row); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Delete(context.Background(), []uint64{row.Id}) })

	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, hash := range []string{"new-a", "new-b"} {
		wg.Add(1)
		go func(next string) {
			defer wg.Done()
			results <- repo.UpdatePasswordIfCurrent(ctx, row.Id, row.Id, "old", next, time.Now(), 0)
		}(hash)
	}
	wg.Wait()
	close(results)
	successes, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrPasswordConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes=%d conflicts=%d", successes, conflicts)
	}
	fresh, err := repo.FindById(ctx, row.Id)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AuthVersion != 1 {
		t.Fatalf("auth_version=%d", fresh.AuthVersion)
	}
}

func TestFailureThresholdBumpsAuthVersion(t *testing.T) {
	db := integrationDB(t)
	repo := NewRepo(db)
	ctx := context.Background()
	row := &SysUser{
		OrgId: 1, Username: fmt.Sprintf("lock_%d", time.Now().UnixNano()),
		PasswordHash: "hash", Nickname: "lock", Status: 1,
		PasswordChangedAt: time.Now(), CreatedBy: 1, UpdatedBy: 1,
	}
	if err := repo.Create(ctx, row); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Delete(context.Background(), []uint64{row.Id}) })
	locked, err := repo.IncrFailCount(ctx, row.Id, row.Id, 1, time.Now().Add(time.Minute))
	if err != nil || !locked {
		t.Fatalf("locked=%v err=%v", locked, err)
	}
	fresh, err := repo.FindById(ctx, row.Id)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AuthVersion != 1 || fresh.LockedUntil == nil {
		t.Fatalf("auth_version=%d locked=%v", fresh.AuthVersion, fresh.LockedUntil)
	}
}
