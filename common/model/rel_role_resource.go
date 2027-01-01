package model

import "time"

// RelRoleResource 角色-资源关联。
type RelRoleResource struct {
	Id           uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RoleId       uint64    `gorm:"column:role_id;not null;default:0;uniqueIndex:uk_rel_role_resources" json:"role_id"`
	ResourceId   uint64    `gorm:"column:resource_id;not null;default:0;uniqueIndex:uk_rel_role_resources" json:"resource_id"`
	ResourceType string    `gorm:"column:resource_type;size:16;not null;default:''" json:"resource_type"`
	CreatedBy    uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}

func (RelRoleResource) TableName() string { return "rel_role_resources" }
