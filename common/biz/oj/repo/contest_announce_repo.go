package repo

import (
	"context"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/paging"
	"gorm.io/gorm"
)

const (
	announcementSelectCols = "id, contest_id, title, content, status, publish_at, created_by, updated_by, created_at, updated_at"
	questionSelectCols     = "id, contest_id, user_id, title, content, reply_content, replied_by, replied_at, status, is_public, created_at, updated_at"
)

// CreateContestAnnouncement 新建公告草稿。
func (r *Repo) CreateContestAnnouncement(ctx context.Context, row *model.OjContestAnnouncement) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// UpdateContestAnnouncement 更新公告字段（按主键）。
func (r *Repo) UpdateContestAnnouncement(ctx context.Context, id uint64, updates map[string]any) error {
	if id == 0 || len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&model.OjContestAnnouncement{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteContestAnnouncements 按 ID 批量删除公告。
func (r *Repo) DeleteContestAnnouncements(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		if err := r.db.WithContext(ctx).Where("id IN ?", batch).Delete(&model.OjContestAnnouncement{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// FindContestAnnouncementById 按主键查公告。
func (r *Repo) FindContestAnnouncementById(ctx context.Context, id uint64) (*model.OjContestAnnouncement, error) {
	if id == 0 {
		return nil, nil
	}
	var row model.OjContestAnnouncement
	err := r.db.WithContext(ctx).Select(announcementSelectCols).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// PageContestAnnouncements 管理端公告分页。
func (r *Repo) PageContestAnnouncements(ctx context.Context, contestId uint64, page, pageSize int, status *int64) ([]model.OjContestAnnouncement, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.OjContestAnnouncement{}).Where("contest_id = ?", contestId)
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjContestAnnouncement
	err := q.Select(announcementSelectCols).
		Order("id DESC").
		Offset(paging.Offset(page, pageSize)).
		Limit(pageSize).
		Find(&rows).Error
	return rows, total, err
}

// ListPublishedContestAnnouncements 门户已发布公告（按发布时间倒序）。
func (r *Repo) ListPublishedContestAnnouncements(ctx context.Context, contestId uint64) ([]model.OjContestAnnouncement, error) {
	var rows []model.OjContestAnnouncement
	err := r.db.WithContext(ctx).
		Select(announcementSelectCols).
		Where("contest_id = ? AND status = ?", contestId, model.AnnouncementStatusPublished).
		Order("publish_at DESC, id DESC").
		Find(&rows).Error
	return rows, err
}

// CreateContestQuestion 选手提问。
func (r *Repo) CreateContestQuestion(ctx context.Context, row *model.OjContestQuestion) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// UpdateContestQuestion 更新提问（回复等）。
func (r *Repo) UpdateContestQuestion(ctx context.Context, id uint64, updates map[string]any) error {
	if id == 0 || len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&model.OjContestQuestion{}).Where("id = ?", id).Updates(updates).Error
}

// FindContestQuestionById 按主键查提问。
func (r *Repo) FindContestQuestionById(ctx context.Context, id uint64) (*model.OjContestQuestion, error) {
	if id == 0 {
		return nil, nil
	}
	var row model.OjContestQuestion
	err := r.db.WithContext(ctx).Select(questionSelectCols).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// PageContestQuestions 管理端提问分页。
func (r *Repo) PageContestQuestions(ctx context.Context, contestId uint64, page, pageSize int, status *int64) ([]model.OjContestQuestion, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.OjContestQuestion{}).Where("contest_id = ?", contestId)
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjContestQuestion
	err := q.Select(questionSelectCols).
		Order("id DESC").
		Offset(paging.Offset(page, pageSize)).
		Limit(pageSize).
		Find(&rows).Error
	return rows, total, err
}

// PagePortalContestQuestions 门户可见提问分页：默认本人全部 + 他人公开；mineOnly 时仅本人。
func (r *Repo) PagePortalContestQuestions(ctx context.Context, contestId, userId uint64, page, pageSize int, mineOnly bool) ([]model.OjContestQuestion, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.OjContestQuestion{}).Where("contest_id = ?", contestId)
	if mineOnly {
		if userId == 0 {
			return nil, 0, nil
		}
		q = q.Where("user_id = ?", userId)
	} else if userId > 0 {
		q = q.Where("user_id = ? OR is_public = ?", userId, 1)
	} else {
		q = q.Where("is_public = ?", 1)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjContestQuestion
	err := q.Select(questionSelectCols).
		Order("created_at DESC, id DESC").
		Offset(paging.Offset(page, pageSize)).
		Limit(pageSize).
		Find(&rows).Error
	return rows, total, err
}

// DeleteContestAnnounceAndQuestions 按竞赛批量清理公告与提问（删赛事务内调用）。
func (r *Repo) deleteContestAnnounceAndQuestions(tx *gorm.DB, contestIds []uint64) error {
	if err := paging.SafeIn(contestIds, func(batch []uint64) error {
		if err := tx.Where("contest_id IN ?", batch).Delete(&model.OjContestAnnouncement{}).Error; err != nil {
			return err
		}
		if err := tx.Where("contest_id IN ?", batch).Delete(&model.OjContestQuestion{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// PublishContestAnnouncement 发布公告并写入发布时间。
func (r *Repo) PublishContestAnnouncement(ctx context.Context, id, updatedBy uint64, publishAt time.Time) error {
	return r.db.WithContext(ctx).Model(&model.OjContestAnnouncement{}).Where("id = ?", id).Updates(map[string]any{
		"status":     model.AnnouncementStatusPublished,
		"publish_at": publishAt,
		"updated_by": updatedBy,
	}).Error
}
