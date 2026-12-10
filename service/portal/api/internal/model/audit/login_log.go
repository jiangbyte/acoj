package audit

import "time"

// LoginLog 登录审计（与 system 共用 sys_login_log）。
type LoginLog struct {
	Id          uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId      uint64    `gorm:"column:user_id;not null;default:0" json:"user_id"`
	Username    string    `gorm:"column:username;size:64;not null;default:''" json:"username"`
	Ip          string    `gorm:"column:ip;size:64;not null;default:''" json:"ip"`
	UserAgent   string    `gorm:"column:user_agent;size:255;not null;default:''" json:"user_agent"`
	Result      string    `gorm:"column:result;size:16;not null;default:''" json:"result"`
	Message     string    `gorm:"column:message;size:255;not null;default:''" json:"message"`
	PrevHash    string    `gorm:"column:prev_hash;size:64;not null;default:''" json:"prev_hash"`
	RowHash     string    `gorm:"column:row_hash;size:64;not null;default:''" json:"row_hash"`
	HashVersion uint8     `gorm:"column:hash_version;not null;default:1" json:"hash_version"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

func (LoginLog) TableName() string { return "sys_login_log" }
