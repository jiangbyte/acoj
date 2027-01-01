// Package schema applies the PostgreSQL schema through GORM AutoMigrate.
package schema

import (
	"context"
	_ "embed"
	"fmt"
	"sync"
	"time"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/model"
	"gorm.io/gorm"
)

var configureMu sync.Mutex

//go:embed seed.sql
var seedSQL string

// Configure disables database foreign keys and keeps updated_at in application code.
func Configure(db *gorm.DB) {
	db.DisableForeignKeyConstraintWhenMigrating = true
	configureMu.Lock()
	defer configureMu.Unlock()
	if db.Callback().Update().Get("acoj:touch_updated_at") == nil {
		_ = db.Callback().Update().Before("gorm:update").Register("acoj:touch_updated_at", touchUpdatedAt)
	}
}

func touchUpdatedAt(tx *gorm.DB) {
	if tx.Statement == nil || tx.Statement.Schema == nil {
		return
	}
	field := tx.Statement.Schema.LookUpField("UpdatedAt")
	if field == nil || field.DBName == "" {
		return
	}
	tx.Statement.SetColumn(field.DBName, time.Now())
}

func models() []any {
	out := model.Tables()
	out = append(out, &audit.Event{})
	return append(out,
		&oj.OjProblem{}, &oj.OjCategory{}, &oj.OjSample{}, &oj.OjTestcase{}, &oj.OjTag{}, &oj.OjProblemTag{}, &oj.OjImportJob{},
		&oj.OjSubmission{}, &oj.OjContest{}, &oj.OjContestProblem{}, &oj.OjContestRegistration{},
		&oj.OjSubmissionCase{}, &oj.OjJudgeTask{}, &oj.OjContestAnnouncement{}, &oj.OjContestQuestion{},
		&oj.OjContestSimilarityBatch{}, &oj.OjContestSimilarityRun{},
	)
}

// Migrate serializes startup across replicas. AutoMigrate, extras, seed data
// and comments run under one advisory lock.
func Migrate(ctx context.Context, db *gorm.DB) error {
	Configure(db)
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(203096775, 1)").Error; err != nil {
			return err
		}
		if err := ensureModels(tx); err != nil {
			return fmt.Errorf("automigrate: %w", err)
		}
		if err := tx.Exec(extrasSQL).Error; err != nil {
			return fmt.Errorf("schema extras: %w", err)
		}
		if err := tx.Exec(commentsSQL).Error; err != nil {
			return fmt.Errorf("table comments: %w", err)
		}
		var ledger bool
		if err := tx.Raw("SELECT to_regclass('acoj_schema_migration') IS NOT NULL").Scan(&ledger).Error; err != nil {
			return err
		}
		if ledger {
			if err := tx.Exec("COMMENT ON TABLE acoj_schema_migration IS 'ACOJ 已应用的数据库迁移版本和提交时间'").Error; err != nil {
				return err
			}
		}
		var users int64
		if err := tx.Raw("SELECT count(*) FROM sys_user").Scan(&users).Error; err != nil {
			return err
		}
		if users == 0 {
			if err := tx.Exec(seedSQL).Error; err != nil {
				return fmt.Errorf("seed: %w", err)
			}
		}
		return nil
	})
}

func ensureModels(tx *gorm.DB) error {
	migrator := tx.Migrator()
	for _, item := range models() {
		if !migrator.HasTable(item) {
			if err := tx.AutoMigrate(item); err != nil {
				return err
			}
			continue
		}
		stmt := &gorm.Statement{DB: tx}
		if err := stmt.Parse(item); err != nil {
			return err
		}
		for _, field := range stmt.Schema.Fields {
			if field.IgnoreMigration || field.DBName == "" {
				continue
			}
			if migrator.HasColumn(item, field.DBName) {
				continue
			}
			if err := migrator.AddColumn(item, field.DBName); err != nil {
				return err
			}
		}
	}
	return nil
}
