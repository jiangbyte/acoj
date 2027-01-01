package model

import "time"

// SysOrg 系统组织。
type SysOrg struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ParentId  uint64    `gorm:"column:parent_id;not null;default:0" json:"parent_id"`
	Name      string    `gorm:"column:name;size:64;not null;default:''" json:"name"`
	Code      string    `gorm:"column:code;size:64;not null;default:'';uniqueIndex:uk_sys_org_code" json:"code"`
	Sort      int64     `gorm:"column:sort;not null;default:0" json:"sort"`
	Status    int64     `gorm:"column:status;not null;default:1" json:"status"`
	CreatedBy uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	UpdatedBy uint64    `gorm:"column:updated_by;not null;default:0" json:"updated_by"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SysOrg) TableName() string { return "sys_org" }
