package shortcut

import "time"

// SysUserShortcut 用户个人快捷入口：只存资源 ID，展示字段始终跟资源走。
type SysUserShortcut struct {
	Id         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId     int64     `gorm:"column:user_id;not null;default:0" json:"user_id"`
	ResourceId int64     `gorm:"column:resource_id;not null;default:0" json:"resource_id"`
	Sort       int64     `gorm:"column:sort;not null;default:0" json:"sort"`
	CreatedBy  int64     `gorm:"column:created_by;not null;default:0" json:"created_by"`
	UpdatedBy  int64     `gorm:"column:updated_by;not null;default:0" json:"updated_by"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SysUserShortcut) TableName() string { return "sys_user_shortcut" }

// MaxPerUser 单用户快捷入口硬上限，list 与 create 共用。
const MaxPerUser = 8
