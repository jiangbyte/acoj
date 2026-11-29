package audit

import (
	"context"

	"gorm.io/gorm"
)

// Repo 审计日志写入（与 system 共用 sys_login_log / sys_oper_log）。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) CreateLoginLog(ctx context.Context, row *LoginLog) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repo) CreateOperLog(ctx context.Context, row *OperLog) error {
	return r.db.WithContext(ctx).Create(row).Error
}
