//go:build integration

package schema

import (
	"os"
	"strings"
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestStartupMigration(t *testing.T) {
	dsn := os.Getenv("TEST_MIGRATION_DSN")
	if dsn == "" {
		t.Skip("make test-migrate")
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
	var name string
	if err := db.Raw("SELECT current_database()").Scan(&name).Error; err != nil || !strings.HasPrefix(name, "acoj_migration_test_") {
		t.Fatalf("expected disposable database: %s %v", name, err)
	}
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			if err := Migrate(t.Context(), db); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	if err := Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	var missing []string
	if err := db.Raw("SELECT tablename FROM pg_tables WHERE schemaname=current_schema() AND coalesce(obj_description(to_regclass(format('%I.%I',schemaname,tablename))), '') = ''").Scan(&missing).Error; err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Fatalf("tables without comments: %v", missing)
	}
	var users int
	if err := db.Raw("SELECT count(*) FROM sys_user WHERE username = 'superadmin'").Scan(&users).Error; err != nil || users != 1 {
		t.Fatalf("expected seeded superadmin: %d %v", users, err)
	}
	var added bool
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'oj_submission' AND column_name = 'sandbox_job_id')").Scan(&added).Error; err != nil || !added {
		t.Fatalf("expected sandbox outbox columns: %v %v", added, err)
	}
	var leftover int
	if err := db.Raw("SELECT count(*) FROM oj_submission WHERE source_code = 'int main(){}'").Scan(&leftover).Error; err != nil {
		t.Fatal(err)
	}
	if leftover > 1 {
		t.Fatalf("legacy submission rows changed: %d", leftover)
	}
	var fks int
	if err := db.Raw("SELECT count(*) FROM pg_constraint WHERE contype = 'f' AND connamespace = (SELECT oid FROM pg_namespace WHERE nspname = current_schema())").Scan(&fks).Error; err != nil || fks != 0 {
		t.Fatalf("expected no foreign keys: %d %v", fks, err)
	}
	var triggers int
	if err := db.Raw("SELECT count(*) FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace WHERE NOT t.tgisinternal AND n.nspname = current_schema()").Scan(&triggers).Error; err != nil || triggers != 0 {
		t.Fatalf("expected no triggers: %d %v", triggers, err)
	}
}
