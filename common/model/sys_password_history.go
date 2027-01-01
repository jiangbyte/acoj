package model

import "time"

// PasswordHistory 密码历史。
type SysPasswordHistory struct {
	Id           uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId       uint64    `gorm:"column:user_id;not null;default:0" json:"user_id"`
	PasswordHash string    `gorm:"column:password_hash;size:100;not null" json:"-"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}

func (SysPasswordHistory) TableName() string { return "sys_password_history" }
