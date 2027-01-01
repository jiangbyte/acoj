package dict

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jiangbyte/acoj/common/paging"
)

// Repo 字典数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func (r *Repo) FindById(ctx context.Context, id uint64) (*SysDict, error) {
	var row SysDict
	err := r.withCtx(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ListByIds 按 ID 批量加载字典行。
func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]SysDict, error) {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var list []SysDict
	if err := paging.SafeIn(ids, func(part []uint64) error {
		var chunk []SysDict
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&chunk).Error; err != nil {
			return err
		}
		list = append(list, chunk...)
		return nil
	}); err != nil {
		return nil, err
	}
	return list, nil
}

// FindTypeByCode 按编码查找字典类型（parent_id 为空且 value 为空）。
func (r *Repo) FindTypeByCode(ctx context.Context, dictCode string) (*SysDict, error) {
	var row SysDict
	err := r.withCtx(ctx).Where("parent_id = 0 AND dict_code = ? AND value = ''", dictCode).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) CountChildren(ctx context.Context, parentIds []uint64) (int64, error) {
	parentIds = paging.UniqueUint64s(parentIds)
	if len(parentIds) == 0 {
		return 0, nil
	}
	var total int64
	if err := paging.SafeIn(parentIds, func(part []uint64) error {
		var n int64
		if err := r.withCtx(ctx).Model(&SysDict{}).Where("parent_id IN ?", part).Count(&n).Error; err != nil {
			return err
		}
		total += n
		return nil
	}); err != nil {
		return 0, err
	}
	return total, nil
}

// PageTypes 分页查询字典类型（固定 parent_id 为空）。
func (r *Repo) PageTypes(ctx context.Context, dictCode, label string, status int64, hasStatus bool, offset, limit int) ([]SysDict, int64, error) {
	q := r.withCtx(ctx).Model(&SysDict{}).Where("parent_id = 0")
	if dictCode != "" {
		q = q.Where("dict_code = ?", dictCode)
	}
	if label != "" {
		q = q.Where("label LIKE ?", "%"+label+"%")
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysDict
	err := q.Order("sort asc, created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// PageItems 分页查询某类型下的字典项（固定 parent_id）。
func (r *Repo) PageItems(ctx context.Context, parentId uint64, label, value string, status int64, hasStatus bool, offset, limit int) ([]SysDict, int64, error) {
	q := r.withCtx(ctx).Model(&SysDict{}).Where("parent_id = ?", parentId)
	if label != "" {
		q = q.Where("label LIKE ?", "%"+label+"%")
	}
	if value != "" {
		q = q.Where("value = ?", value)
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysDict
	err := q.Order("sort asc, created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// ListEnabledItemsByCode 按编码取启用中的字典项（排除类型行）。
func (r *Repo) ListEnabledItemsByCode(ctx context.Context, dictCode string) ([]SysDict, error) {
	var list []SysDict
	err := r.withCtx(ctx).
		Where("dict_code = ? AND parent_id <> 0 AND status = 1", dictCode).
		Order("sort asc, created_at asc").
		Find(&list).Error
	return list, err
}

func (r *Repo) Create(ctx context.Context, row *SysDict) error {
	// Create 会跳过零值且可能回填默认 status；先固定目标值再补写
	wantStatus := row.Status
	db := r.withCtx(ctx)
	if err := db.Create(row).Error; err != nil {
		return err
	}
	return db.Exec("UPDATE sys_dict SET status = ?, updated_at = ? WHERE id = ?", wantStatus, time.Now(), row.Id).Error
}

func (r *Repo) Save(ctx context.Context, row *SysDict) error {
	return r.withCtx(ctx).Where("id = ?", row.Id).Save(row).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&SysDict{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}
