package biz_user

import (
	"context"

	"gorm.io/gorm"

	"github.com/jiangbyte/acoj/common/batchutil"
)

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

// FindPublicById 公开主页查询：只取脱敏字段（不含登录名）。
func (r *Repo) FindPublicById(ctx context.Context, id uint64) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).
		Select("id, nickname, avatar, status, created_at").
		Where("id = ?", id).
		First(&u).Error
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

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]BizUser, error) {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var out []BizUser
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		var rows []BizUser
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&rows).Error; err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// MapPublicBriefByIds 批量取公开展示字段（不含密码/邮箱等敏感列）。
func (r *Repo) MapPublicBriefByIds(ctx context.Context, ids []uint64) (map[uint64]BizUser, error) {
	ids = batchutil.UniqueUint64s(ids)
	out := make(map[uint64]BizUser, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	const cols = "id, nickname, avatar, status, created_at"
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		var rows []BizUser
		if err := r.withCtx(ctx).Select(cols).Where("id IN ?", part).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, u := range rows {
			out[u.Id] = u
		}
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
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Create(ctx context.Context, u *BizUser) error {
	return r.withCtx(ctx).Create(u).Error
}

func (r *Repo) Save(ctx context.Context, u *BizUser) error {
	return r.withCtx(ctx).Where("id = ?", u.Id).Save(u).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&BizUser{}).Error; err != nil {
			return err
		}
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
	if userId == 0 || keep < 0 {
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
	// 2. 删除不在保留集中的历史
	q := r.withCtx(ctx).Where("user_id = ?", userId)
	if len(keepIds) > 0 {
		q = q.Where("id NOT IN ?", keepIds)
	}
	return q.Delete(&PasswordHistory{}).Error
}

func (r *Repo) DeletePasswordHistoryByUserIds(ctx context.Context, userIds []uint64) error {
	userIds = batchutil.UniqueUint64s(userIds)
	if len(userIds) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(userIds, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("user_id IN ?", part).Delete(&PasswordHistory{}).Error; err != nil {
			return err
		}
	}
	return nil
}
