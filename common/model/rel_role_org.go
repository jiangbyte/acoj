package model

import "time"

// RelRoleOrg 角色-指定部门关联。
type RelRoleOrg struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RoleId    uint64    `gorm:"column:role_id;not null;default:0;uniqueIndex:uk_rel_role_orgs" json:"role_id"`
	OrgId     uint64    `gorm:"column:org_id;not null;default:0;uniqueIndex:uk_rel_role_orgs" json:"org_id"`
	CreatedBy uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (RelRoleOrg) TableName() string { return "rel_role_orgs" }
