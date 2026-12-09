package auditoutbox

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ShouldAsync 仅将低风险普通写操作放入 outbox；安全相关审计保持同步。
func ShouldAsync(path string) bool {
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")
	for _, p := range parts {
		if p == "api" || (len(p) > 1 && p[0] == 'v') {
			continue
		}
		switch p {
		case "notice", "file", "shortcut":
			return true
		default:
			return false
		}
	}
	return false
}

const (
	statusPending    = 0
	statusProcessing = 1
	statusFailed     = 2
	maxAttempts      = 10
	claimLease       = 30 * time.Second
	finalizeWindow   = 2 * time.Minute
)

// Event 普通操作审计的可靠外箱事件。
type Event struct {
	Id          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserId      uint64     `gorm:"column:user_id"`
	Username    string     `gorm:"column:username"`
	Module      string     `gorm:"column:module"`
	Action      string     `gorm:"column:action"`
	Method      string     `gorm:"column:method"`
	Path        string     `gorm:"column:path"`
	ReqBody     string     `gorm:"column:req_body"`
	Ip          string     `gorm:"column:ip"`
	LatencyMs   int64      `gorm:"column:latency_ms"`
	Result      string     `gorm:"column:result"`
	Message     string     `gorm:"column:message"`
	Finalized   bool       `gorm:"column:finalized"`
	Status      int64      `gorm:"column:status"`
	Attempts    int        `gorm:"column:attempts"`
	NextRetryAt time.Time  `gorm:"column:next_retry_at"`
	LockedUntil *time.Time `gorm:"column:locked_until"`
	LastError   string     `gorm:"column:last_error"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (Event) TableName() string { return "sys_audit_outbox" }

// Store 负责 outbox 入队、请求完成回填和后台封链。
type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) Begin(ctx context.Context, event *Event) (uint64, error) {
	if s == nil || event == nil {
		return 0, nil
	}
	event.Status = statusPending
	event.Finalized = false
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}
	event.NextRetryAt = time.Now()
	if err := s.db.WithContext(ctx).Create(event).Error; err != nil {
		return 0, err
	}
	return event.Id, nil
}

func (s *Store) Finish(ctx context.Context, id uint64, result, message string, latencyMs int64) error {
	if s == nil || id == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Model(&Event{}).Where("id = ? AND status = ?", id, statusPending).
		Updates(map[string]any{
			"finalized": true, "result": result, "message": message,
			"latency_ms": latencyMs, "next_retry_at": time.Now(),
		}).Error
}

// Start 启动可多实例并发运行的 outbox worker；返回幂等停止函数。
func (s *Store) Start(handler func(context.Context, *Event) error) func() {
	if s == nil || handler == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			s.process(ctx, handler)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-done
		})
	}
}

func (s *Store) process(ctx context.Context, handler func(context.Context, *Event) error) {
	for ctx.Err() == nil {
		event, ok, err := s.claim(ctx)
		if err != nil {
			logx.Errorf("claim audit outbox: %v", err)
			return
		}
		if !ok {
			return
		}
		if !event.Finalized {
			event.Result = "fail"
			event.Message = "请求结果未回填，按未完成审计"
		}
		if err := handler(ctx, event); err != nil {
			s.retry(ctx, event, err)
			continue
		}
		_ = s.db.WithContext(ctx).Where("id = ?", event.Id).Delete(&Event{}).Error
	}
}

func (s *Store) claim(ctx context.Context) (*Event, bool, error) {
	var event Event
	found := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		result := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ?", statusPending).
			Where("next_retry_at <= ?", now).
			Where("(finalized = ? OR created_at < ?)", true, now.Add(-finalizeWindow)).
			Where("locked_until IS NULL OR locked_until < ?", now).
			Order("id asc").Limit(1).Find(&event)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}
		lease := now.Add(claimLease)
		if err := tx.Model(&Event{}).Where("id = ?", event.Id).Updates(map[string]any{
			"attempts": gorm.Expr("attempts + 1"), "locked_until": lease,
			"status": statusProcessing,
		}).Error; err != nil {
			return err
		}
		event.Attempts++
		event.LockedUntil = &lease
		found = true
		return nil
	})
	return &event, found, err
}

func (s *Store) retry(ctx context.Context, event *Event, processErr error) {
	delay := time.Second << min(event.Attempts-1, 8)
	if delay > 5*time.Minute {
		delay = 5 * time.Minute
	}
	updates := map[string]any{
		"locked_until": nil,
		"last_error":   truncate(processErr.Error(), 512),
	}
	if event.Attempts >= maxAttempts {
		updates["status"] = statusFailed
		logx.Errorf("audit outbox %d failed after %d attempts: %v", event.Id, event.Attempts, processErr)
	} else {
		updates["status"] = statusPending
		updates["next_retry_at"] = time.Now().Add(delay)
	}
	_ = s.db.WithContext(ctx).Model(&Event{}).Where("id = ?", event.Id).Updates(updates).Error
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (e *Event) Validate() error {
	if e == nil || e.Method == "" || e.Path == "" {
		return fmt.Errorf("invalid audit event")
	}
	return nil
}
