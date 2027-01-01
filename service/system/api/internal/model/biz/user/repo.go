package user

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiangbyte/acoj/common/paging"
)

var ErrPasswordConflict = errors.New("password changed concurrently")

// Repo 门户用户数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func (r *Repo) FindByUsername(ctx context.Context, username string) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByEmail 按绑定邮箱精确查找。
func (r *Repo) FindByEmail(ctx context.Context, email string) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) FindById(ctx context.Context, id uint64) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).Where("id = ?", id).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) FindByIdForUpdate(ctx context.Context, id uint64) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) UpdateFields(ctx context.Context, userId uint64, fields map[string]any) error {
	if userId == 0 || len(fields) == 0 {
		return nil
	}
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).Updates(fields).Error
}

func (r *Repo) UpdateUnlock(ctx context.Context, userId, updatedBy uint64) error {
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).
		Updates(map[string]any{"fail_count": 0, "locked_until": nil, "updated_by": updatedBy}).Error
}

func (r *Repo) BumpAuthVersion(ctx context.Context, userId uint64) error {
	if userId == 0 {
		return nil
	}
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).
		Updates(map[string]any{"auth_version": gorm.Expr("auth_version + 1")}).Error
}

func (r *Repo) UpdatePasswordIfCurrent(ctx context.Context, userId, updatedBy uint64, oldHash, hash string, changedAt time.Time, mustChange int64) error {
	res := r.withCtx(ctx).Model(&BizUser{}).
		Where("id = ? AND password_hash = ?", userId, oldHash).
		Updates(map[string]any{
			"password_hash": hash, "password_changed_at": changedAt, "must_change_password": mustChange,
			"fail_count": 0, "locked_until": nil, "updated_by": updatedBy,
			"auth_version": gorm.Expr("auth_version + 1"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return ErrPasswordConflict
	}
	return nil
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]BizUser, error) {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var out []BizUser
	if err := paging.SafeIn(ids, func(part []uint64) error {
		var rows []BizUser
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&rows).Error; err != nil {
			return err
		}
		out = append(out, rows...)
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// MapBriefByIds 批量取管理端展示字段，避免加载密码等无关列。
func (r *Repo) MapBriefByIds(ctx context.Context, ids []uint64) (map[uint64]BizUser, error) {
	ids = paging.UniqueUint64s(ids)
	out := make(map[uint64]BizUser, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	if err := paging.SafeIn(ids, func(part []uint64) error {
		var rows []BizUser
		if err := r.withCtx(ctx).
			Select("id", "username", "nickname", "status").
			Where("id IN ?", part).
			Find(&rows).Error; err != nil {
			return err
		}
		for _, u := range rows {
			out[u.Id] = u
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// Page 分页查询门户用户。
func (r *Repo) Page(ctx context.Context, username string, status int64, hasStatus bool, offset, limit int) ([]BizUser, int64, error) {
	q := r.withCtx(ctx).Model(&BizUser{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []BizUser
	err := q.Select(
		"id", "username", "nickname", "avatar", "email", "status",
		"fail_count", "locked_until", "password_changed_at", "must_change_password",
		"created_by", "updated_by", "created_at", "updated_at",
	).Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Create(ctx context.Context, u *BizUser) error {
	return r.withCtx(ctx).Create(u).Error
}

func (r *Repo) Save(ctx context.Context, u *BizUser) error {
	return r.withCtx(ctx).Where("id = ?", u.Id).Save(u).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&BizUser{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (r *Repo) AddPasswordHistory(ctx context.Context, row *PasswordHistory) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) ListRecentPasswordHashes(ctx context.Context, userId uint64, limit int) ([]string, error) {
	if userId == 0 || limit <= 0 {
		return nil, nil
	}
	var hashes []string
	err := r.withCtx(ctx).Model(&PasswordHistory{}).
		Where("user_id = ?", userId).
		Order("created_at desc").
		Limit(limit).
		Pluck("password_hash", &hashes).Error
	return hashes, err
}

// TrimPasswordHistory 仅保留最近 keep 条密码历史。
func (r *Repo) TrimPasswordHistory(ctx context.Context, userId uint64, keep int) error {
	if userId == 0 || keep <= 0 {
		return nil
	}
	// 1. 取出应保留的最近 keep 条 id
	var keepIds []uint64
	err := r.withCtx(ctx).Model(&PasswordHistory{}).
		Where("user_id = ?", userId).
		Order("created_at desc").
		Limit(keep).
		Pluck("id", &keepIds).Error
	if err != nil {
		return err
	}
	// 2. 查出全部 id，删掉不在保留集中的（避免 NOT IN）
	var allIds []uint64
	if err := r.withCtx(ctx).Model(&PasswordHistory{}).Where("user_id = ?", userId).Pluck("id", &allIds).Error; err != nil {
		return err
	}
	keepSet := make(map[uint64]struct{}, len(keepIds))
	for _, id := range keepIds {
		keepSet[id] = struct{}{}
	}
	delIds := make([]uint64, 0)
	for _, id := range allIds {
		if _, ok := keepSet[id]; !ok {
			delIds = append(delIds, id)
		}
	}
	if err := paging.SafeIn(delIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&PasswordHistory{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (r *Repo) DeletePasswordHistoryByUserIds(ctx context.Context, userIds []uint64) error {
	userIds = paging.UniqueUint64s(userIds)
	if len(userIds) == 0 {
		return nil
	}
	if err := paging.SafeIn(userIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("user_id IN ?", part).Delete(&PasswordHistory{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}
