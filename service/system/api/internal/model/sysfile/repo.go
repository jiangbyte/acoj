package sysfile

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jiangbyte/acoj/common/paging"
)

// Repo 系统文件元数据与上传会话。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func fileSelect() []string {
	return []string{
		"id", "object_key", "original_name", "content_type", "size_bytes",
		"merkle_sha256", "chunk_count", "provider", "access_mode",
		"biz_type", "biz_id", "created_by", "updated_by", "created_at", "updated_at",
	}
}

func (r *Repo) FindById(ctx context.Context, id uint64) (*SysFile, error) {
	var row SysFile
	err := r.withCtx(ctx).Select(fileSelect()).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) FindByObjectKey(ctx context.Context, objectKey string) (*SysFile, error) {
	var row SysFile
	err := r.withCtx(ctx).Select(fileSelect()).Where("object_key = ?", objectKey).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Page 管理端分页；createdBy>0 时仅属主（对齐非全局数据范围）。
func (r *Repo) Page(ctx context.Context, originalName, objectKey, bizType string, createdBy uint64, offset, limit int) ([]SysFile, int64, error) {
	q := r.withCtx(ctx).Model(&SysFile{})
	if originalName != "" {
		q = q.Where("original_name LIKE ?", "%"+originalName+"%")
	}
	if objectKey != "" {
		q = q.Where("object_key LIKE ?", "%"+objectKey+"%")
	}
	if bizType != "" {
		q = q.Where("biz_type = ?", bizType)
	}
	if createdBy > 0 {
		q = q.Where("created_by = ?", createdBy)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysFile
	err := q.Select(fileSelect()).Order("id desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Create(ctx context.Context, row *SysFile) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&SysFile{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]SysFile, error) {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var list []SysFile
	if err := paging.SafeIn(ids, func(part []uint64) error {
		var chunk []SysFile
		if err := r.withCtx(ctx).Select(fileSelect()).Where("id IN ?", part).Find(&chunk).Error; err != nil {
			return err
		}
		list = append(list, chunk...)
		return nil
	}); err != nil {
		return nil, err
	}
	return list, nil
}

// CreateUpload 写入上传会话。
func (r *Repo) CreateUpload(ctx context.Context, row *SysFileUpload) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) FindUploadByUploadId(ctx context.Context, uploadID string) (*SysFileUpload, error) {
	var row SysFileUpload
	err := r.withCtx(ctx).
		Select("id", "upload_id", "object_key", "original_name", "content_type", "biz_type", "biz_id", "status", "expire_at", "created_by", "created_at", "updated_at").
		Where("upload_id = ?", uploadID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CasUploadStatus 仅当当前 status=from 时更新为 to；返回是否抢到状态。
// DeleteUpload 删除上传会话行（complete/abort 后清理，防表无限增长）。
func (r *Repo) DeleteUpload(ctx context.Context, uploadID string) error {
	return r.withCtx(ctx).Where("upload_id = ?", uploadID).Delete(&SysFileUpload{}).Error
}

func (r *Repo) CasUploadStatus(ctx context.Context, uploadID string, from, to int64) (bool, error) {
	res := r.withCtx(ctx).Model(&SysFileUpload{}).
		Where("upload_id = ? AND status = ?", uploadID, from).
		Updates(map[string]any{"status": to, "updated_at": time.Now()})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}
