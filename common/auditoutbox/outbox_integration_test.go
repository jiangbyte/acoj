//go:build integration

package auditoutbox

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestClaimFinalizeAndRetry(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN not set")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Event{}); err != nil {
		t.Fatal(err)
	}
	store := New(db)
	ctx := context.Background()
	event := &Event{
		Method: "POST", Path: fmt.Sprintf("/integration/%d", time.Now().UnixNano()),
		Result: "success", Finalized: true, CreatedAt: time.Now(),
	}
	id, err := store.Begin(ctx, event)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Delete(&Event{}, id).Error })
	if err := store.Finish(ctx, id, "success", "ok", 1); err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := store.claim(ctx)
	if err != nil || !ok || claimed.Id != id {
		t.Fatalf("claimed=%+v ok=%v err=%v", claimed, ok, err)
	}
	if claimed.Result != "success" || !claimed.Finalized {
		t.Fatalf("event=%+v", claimed)
	}
	store.retry(ctx, claimed, context.DeadlineExceeded)
	var after Event
	if err := db.First(&after, id).Error; err != nil {
		t.Fatal(err)
	}
	if after.Attempts != 1 || after.LastError == "" {
		t.Fatalf("after retry=%+v", after)
	}
}
