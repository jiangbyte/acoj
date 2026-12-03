package dict

import "time"

// SysDict 系统字典：parent_id 空为类型，否则为字典项（portal 只读复用 sys_dict）。
type SysDict struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ParentId  uint64    `gorm:"column:parent_id;not null;default:0" json:"parent_id"`
	DictCode  string    `gorm:"column:dict_code;size:64;not null;default:''" json:"dict_code"`
	Label     string    `gorm:"column:label;size:128;not null;default:''" json:"label"`
	Value     string    `gorm:"column:value;size:128;not null;default:''" json:"value"`
	Sort      int64     `gorm:"column:sort;not null;default:0" json:"sort"`
	Status    int64     `gorm:"column:status;not null;default:1" json:"status"`
	Remark    string    `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
	CreatedBy uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	UpdatedBy uint64    `gorm:"column:updated_by;not null;default:0" json:"updated_by"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SysDict) TableName() string { return "sys_dict" }
