package notice

import (
	"context"

	"gorm.io/gorm"

	"github.com/jiangbyte/acoj/common/paging"
)

// Repo 通知公告数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

const noticeSelect = "id, title, content, type, status, side, sort, publish_at, remark, created_by, updated_by, created_at, updated_at"

func (r *Repo) FindById(ctx context.Context, id uint64) (*SysNotice, error) {
	var row SysNotice
	err := r.withCtx(ctx).
		Select(noticeSelect).
		Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ListByIds 按 ID 批量加载。
func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]SysNotice, error) {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var list []SysNotice
	if err := paging.SafeIn(ids, func(part []uint64) error {
		var chunk []SysNotice
		if err := r.withCtx(ctx).
			Select(noticeSelect).
			Where("id IN ?", part).Find(&chunk).Error; err != nil {
			return err
		}
		list = append(list, chunk...)
		return nil
	}); err != nil {
		return nil, err
	}
	return list, nil
}

// Page 管理端分页；按 side 过滤，status 仅在 hasStatus 时过滤。
func (r *Repo) Page(ctx context.Context, side, title string, typ, status int64, hasType, hasStatus bool, offset, limit int) ([]SysNotice, int64, error) {
	q := r.withCtx(ctx).Model(&SysNotice{}).Where("side = ?", side)
	if title != "" {
		q = q.Where("title LIKE ?", "%"+title+"%")
	}
	if hasType {
		q = q.Where("type = ?", typ)
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysNotice
	err := q.Select(noticeSelect).
		Order("sort asc, publish_at desc, created_at desc").
		Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// PagePublished 指定端侧的已发布分页。
func (r *Repo) PagePublished(ctx context.Context, side, title string, typ int64, hasType bool, offset, limit int) ([]SysNotice, int64, error) {
	q := r.withCtx(ctx).Model(&SysNotice{}).Where("side = ? AND status = ?", side, StatusPublished)
	if title != "" {
		q = q.Where("title LIKE ?", "%"+title+"%")
	}
	if hasType {
		q = q.Where("type = ?", typ)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysNotice
	err := q.Select(noticeSelect).
		Order("sort asc, publish_at desc, created_at desc").
		Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Create(ctx context.Context, row *SysNotice) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) Save(ctx context.Context, row *SysNotice) error {
	return r.withCtx(ctx).Where("id = ?", row.Id).Save(row).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&SysNotice{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}
