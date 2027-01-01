package model

import "time"

// RelUserRole 用户-角色关联。
type RelUserRole struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId    uint64    `gorm:"column:user_id;not null;default:0;uniqueIndex:uk_rel_user_role" json:"user_id"`
	RoleId    uint64    `gorm:"column:role_id;not null;default:0;uniqueIndex:uk_rel_user_role" json:"role_id"`
	CreatedBy uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (RelUserRole) TableName() string { return "rel_user_role" }
