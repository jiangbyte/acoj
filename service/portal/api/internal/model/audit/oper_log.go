package audit

import "time"

// OperLog 操作审计（与 system 共用 sys_oper_log）。
type OperLog struct {
	Id          uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId      uint64    `gorm:"column:user_id;not null;default:0" json:"user_id"`
	Username    string    `gorm:"column:username;size:64;not null;default:''" json:"username"`
	Module      string    `gorm:"column:module;size:64;not null;default:''" json:"module"`
	Action      string    `gorm:"column:action;size:64;not null;default:''" json:"action"`
	Method      string    `gorm:"column:method;size:16;not null;default:''" json:"method"`
	Path        string    `gorm:"column:path;size:255;not null;default:''" json:"path"`
	ReqBody     string    `gorm:"column:req_body;size:2000;not null;default:''" json:"req_body"`
	Ip          string    `gorm:"column:ip;size:64;not null;default:''" json:"ip"`
	LatencyMs   int64     `gorm:"column:latency_ms;not null;default:0" json:"latency_ms"`
	Result      string    `gorm:"column:result;size:16;not null;default:''" json:"result"`
	Message     string    `gorm:"column:message;size:512;not null;default:''" json:"message"`
	PrevHash    string    `gorm:"column:prev_hash;size:64;not null;default:''" json:"prev_hash"`
	RowHash     string    `gorm:"column:row_hash;size:64;not null;default:''" json:"row_hash"`
	HashVersion uint8     `gorm:"column:hash_version;not null;default:1" json:"hash_version"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

func (OperLog) TableName() string { return "sys_oper_log" }
