package dict

import (
	"context"

	"gorm.io/gorm"
)

// Repo 字典只读访问（portal 复用同一张 sys_dict）。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

// ListEnabledItemsByCode 按编码取启用中的字典项（排除类型行）。
func (r *Repo) ListEnabledItemsByCode(ctx context.Context, dictCode string) ([]SysDict, error) {
	var list []SysDict
	err := r.db.WithContext(ctx).
		Where("dict_code = ? AND parent_id <> 0 AND status = 1", dictCode).
		Order("sort asc, created_at asc").
		Find(&list).Error
	return list, err
}
