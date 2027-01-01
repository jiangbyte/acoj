package repo

import (
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/paging"
	"gorm.io/gorm"
)

// CreateContest 创建竞赛。
func (r *Repo) CreateContest(ctx context.Context, row *model.OjContest) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// SaveContest 保存竞赛。
func (r *Repo) SaveContest(ctx context.Context, row *model.OjContest) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// FindContestById 按主键查竞赛。
func (r *Repo) FindContestById(ctx context.Context, id uint64) (*model.OjContest, error) {
	var row model.OjContest
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// ListContestsByIds 按 ID 批量加载竞赛（显式列）。
func (r *Repo) ListContestsByIds(ctx context.Context, ids []uint64) ([]model.OjContest, error) {
	ids = paging.UniqueUint64s(ids)
	out := make([]model.OjContest, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var rows []model.OjContest
		if err := r.db.WithContext(ctx).
			Select("id, title, mode, status, start_at, end_at").
			Where("id IN ?", batch).
			Find(&rows).Error; err != nil {
			return err
		}
		out = append(out, rows...)
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// MapContestTitlesByIds 批量取竞赛标题，供提交列表组装（禁止循环单查）。
func (r *Repo) MapContestTitlesByIds(ctx context.Context, ids []uint64) (map[uint64]string, error) {
	rows, err := r.ListContestsByIds(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uint64]string, len(rows))
	for i := range rows {
		out[rows[i].Id] = rows[i].Title
	}
	return out, nil
}

// DeleteContests 批量删除竞赛：级联组题/报名，并清空提交上的竞赛挂载（不删提交本身）。
func (r *Repo) DeleteContests(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 分批删组题、报名、公告/提问，避免单次 IN 过大
		if err := paging.SafeIn(ids, func(batch []uint64) error {
			if err := tx.Where("contest_id IN ?", batch).Delete(&model.OjContestProblem{}).Error; err != nil {
				return err
			}
			if err := tx.Where("contest_id IN ?", batch).Delete(&model.OjContestRegistration{}).Error; err != nil {
				return err
			}
			if err := r.deleteContestAnnounceAndQuestions(tx, batch); err != nil {
				return err
			}
			if err := tx.Where("contest_id IN ?", batch).Delete(&model.OjContestSimilarityRun{}).Error; err != nil {
				return err
			}
			if err := tx.Where("contest_id IN ?", batch).Delete(&model.OjContestSimilarityBatch{}).Error; err != nil {
				return err
			}
			// 2. 提交保留练习痕迹：仅解开竞赛关联
			if err := tx.Model(&model.OjSubmission{}).
				Where("contest_id IN ?", batch).
				Updates(map[string]any{"contest_id": 0, "contest_problem_id": 0}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", batch).Delete(&model.OjContest{}).Error; err != nil {
				return err
			}
			return nil
		}); err != nil {
			return err
		}
		return nil
	})
}

// PageContests 管理端分页。
func (r *Repo) PageContests(ctx context.Context, page, pageSize int, title, mode string, status *int64) ([]model.OjContest, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.OjContest{})
	if title = strings.TrimSpace(title); title != "" {
		q = q.Where("title LIKE ?", "%"+title+"%")
	}
	if mode = strings.TrimSpace(mode); mode != "" {
		q = q.Where("mode = ?", mode)
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjContest
	err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

// PagePublishedContests 门户分页（仅已发布/已结束）。
// 可见性：公开赛所有人可见；私有赛仅已报名（被邀请）用户可见。
func (r *Repo) PagePublishedContests(ctx context.Context, page, pageSize int, phase string, now time.Time, viewerUserId uint64) ([]model.OjContest, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.OjContest{}).Where("status IN ?", []int64{model.ContestStatusPublished, model.ContestStatusEnded})
	switch strings.ToLower(strings.TrimSpace(phase)) {
	case "upcoming":
		q = q.Where("status = ? AND start_at > ?", model.ContestStatusPublished, now)
	case "running":
		q = q.Where("status = ? AND start_at <= ? AND end_at >= ?", model.ContestStatusPublished, now, now)
	case "ended":
		q = q.Where("status = ? OR end_at < ?", model.ContestStatusEnded, now)
	}
	if viewerUserId == 0 {
		q = q.Where("visibility = ?", model.ContestVisibilityPublic)
	} else {
		q = q.Where(
			"visibility = ? OR id IN (SELECT contest_id FROM oj_contest_registration WHERE user_id = ?)",
			model.ContestVisibilityPublic, viewerUserId,
		)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjContest
	err := q.Order("start_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

// ReplaceContestProblems 全量替换竞赛题目（短事务）。
func (r *Repo) ReplaceContestProblems(ctx context.Context, contestId uint64, rows []model.OjContestProblem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("contest_id = ?", contestId).Delete(&model.OjContestProblem{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(&rows).Error
	})
}

// ListContestProblems 列出竞赛题目（按 sort）。
func (r *Repo) ListContestProblems(ctx context.Context, contestId uint64) ([]model.OjContestProblem, error) {
	var rows []model.OjContestProblem
	err := r.db.WithContext(ctx).
		Select("id, contest_id, problem_id, label, score, sort, created_at, updated_at").
		Where("contest_id = ?", contestId).
		Order("sort ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

// FindContestProblem 按竞赛+题目查绑定。
func (r *Repo) FindContestProblem(ctx context.Context, contestId, problemId uint64) (*model.OjContestProblem, error) {
	var row model.OjContestProblem
	err := r.db.WithContext(ctx).Where("contest_id = ? AND problem_id = ?", contestId, problemId).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// CountContestProblems 统计组题数。
func (r *Repo) CountContestProblems(ctx context.Context, contestIds []uint64) (map[uint64]int64, error) {
	out := make(map[uint64]int64, len(contestIds))
	contestIds = paging.UniqueUint64s(contestIds)
	if len(contestIds) == 0 {
		return out, nil
	}
	type row struct {
		ContestId uint64
		Cnt       int64
	}
	if err := paging.SafeIn(contestIds, func(batch []uint64) error {
		var rows []row
		if err := r.db.WithContext(ctx).Model(&model.OjContestProblem{}).
			Select("contest_id, COUNT(*) AS cnt").
			Where("contest_id IN ?", batch).
			Group("contest_id").
			Find(&rows).Error; err != nil {
			return err
		}
		for _, it := range rows {
			out[it.ContestId] = it.Cnt
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// CountContestRegistrations 统计报名数。
func (r *Repo) CountContestRegistrations(ctx context.Context, contestIds []uint64) (map[uint64]int64, error) {
	out := make(map[uint64]int64, len(contestIds))
	contestIds = paging.UniqueUint64s(contestIds)
	if len(contestIds) == 0 {
		return out, nil
	}
	type row struct {
		ContestId uint64
		Cnt       int64
	}
	if err := paging.SafeIn(contestIds, func(batch []uint64) error {
		var rows []row
		if err := r.db.WithContext(ctx).Model(&model.OjContestRegistration{}).
			Select("contest_id, COUNT(*) AS cnt").
			Where("contest_id IN ?", batch).
			Group("contest_id").
			Find(&rows).Error; err != nil {
			return err
		}
		for _, it := range rows {
			out[it.ContestId] = it.Cnt
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// MapUserRegisteredContestIds 批量判断用户在给定竞赛中的报名状态。
func (r *Repo) MapUserRegisteredContestIds(ctx context.Context, userId uint64, contestIds []uint64) (map[uint64]bool, error) {
	out := make(map[uint64]bool, len(contestIds))
	if userId == 0 {
		return out, nil
	}
	contestIds = paging.UniqueUint64s(contestIds)
	if len(contestIds) == 0 {
		return out, nil
	}
	if err := paging.SafeIn(contestIds, func(batch []uint64) error {
		var ids []uint64
		if err := r.db.WithContext(ctx).Model(&model.OjContestRegistration{}).
			Where("user_id = ? AND contest_id IN ?", userId, batch).
			Pluck("contest_id", &ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			out[id] = true
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateContestRegistration 报名。
func (r *Repo) CreateContestRegistration(ctx context.Context, row *model.OjContestRegistration) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// CreateContestRegistrations 批量邀请报名：已存在的跳过，短事务写入。
func (r *Repo) CreateContestRegistrations(ctx context.Context, contestId uint64, userIds []uint64) (int, error) {
	userIds = paging.UniqueUint64s(userIds)
	if contestId == 0 || len(userIds) == 0 {
		return 0, nil
	}
	created := 0
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := paging.SafeIn(userIds, func(batch []uint64) error {
			var exist []uint64
			if err := tx.Model(&model.OjContestRegistration{}).
				Where("contest_id = ? AND user_id IN ?", contestId, batch).
				Pluck("user_id", &exist).Error; err != nil {
				return err
			}
			existSet := make(map[uint64]struct{}, len(exist))
			for _, id := range exist {
				existSet[id] = struct{}{}
			}
			rows := make([]model.OjContestRegistration, 0, len(batch))
			for _, uid := range batch {
				if uid == 0 {
					continue
				}
				if _, ok := existSet[uid]; ok {
					continue
				}
				rows = append(rows, model.OjContestRegistration{ContestId: contestId, UserId: uid})
			}
			if len(rows) == 0 {
				return nil
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
			created += len(rows)
			return nil
		}); err != nil {
			return err
		}
		return nil
	})
	return created, err
}

// FindContestRegistration 查报名。
func (r *Repo) FindContestRegistration(ctx context.Context, contestId, userId uint64) (*model.OjContestRegistration, error) {
	var row model.OjContestRegistration
	err := r.db.WithContext(ctx).Where("contest_id = ? AND user_id = ?", contestId, userId).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// DeleteContestRegistration 退赛。
func (r *Repo) DeleteContestRegistration(ctx context.Context, contestId, userId uint64) error {
	return r.db.WithContext(ctx).Where("contest_id = ? AND user_id = ?", contestId, userId).Delete(&model.OjContestRegistration{}).Error
}

// PageContestRegistrations 报名分页。
func (r *Repo) PageContestRegistrations(ctx context.Context, contestId uint64, page, pageSize int) ([]model.OjContestRegistration, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.OjContestRegistration{}).Where("contest_id = ?", contestId)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjContestRegistration
	err := q.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

// PageContestsRegisteredByUser 当前用户已报名竞赛分页（按报名 id 倒序），再批量加载竞赛。
func (r *Repo) PageContestsRegisteredByUser(ctx context.Context, userId uint64, page, pageSize int) ([]model.OjContest, int64, error) {
	if userId == 0 {
		return nil, 0, nil
	}
	// 1. 报名总数
	q := r.db.WithContext(ctx).Model(&model.OjContestRegistration{}).Where("user_id = ?", userId)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return nil, 0, nil
	}

	// 2. 分页取出 contest_id（保持报名先后）
	var regs []model.OjContestRegistration
	if err := q.Select("id, contest_id").
		Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&regs).Error; err != nil {
		return nil, 0, err
	}
	if len(regs) == 0 {
		return nil, total, nil
	}
	ids := make([]uint64, 0, len(regs))
	for _, reg := range regs {
		ids = append(ids, reg.ContestId)
	}

	// 3. IN 批量加载竞赛列表字段，禁止循环单查
	byId := make(map[uint64]model.OjContest, len(ids))
	if err := paging.SafeIn(paging.UniqueUint64s(ids), func(batch []uint64) error {
		var rows []model.OjContest
		if err := r.db.WithContext(ctx).
			Select("id, title, mode, status, start_at, end_at, register_type, visibility").
			Where("id IN ?", batch).
			Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			byId[rows[i].Id] = rows[i]
		}
		return nil
	}); err != nil {
		return nil, 0, err
	}

	// 4. 按报名顺序组装（跳过已删竞赛）
	out := make([]model.OjContest, 0, len(regs))
	for _, reg := range regs {
		if c, ok := byId[reg.ContestId]; ok {
			out = append(out, c)
		}
	}
	return out, total, nil
}

// ListRecentContestsRegisteredByUserVisible 用户报名竞赛近期列表，按观众可见性过滤（草稿排除）。
func (r *Repo) ListRecentContestsRegisteredByUserVisible(ctx context.Context, profileUserId, viewerUserId uint64, limit int) ([]model.OjContest, error) {
	if profileUserId == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 5
	}
	if limit > 10 {
		limit = 10
	}

	// 1. 多取一批报名再过滤，避免可见性裁切后不足；上限防扫太多
	fetchN := limit * 5
	if fetchN > 50 {
		fetchN = 50
	}
	var regs []model.OjContestRegistration
	if err := r.db.WithContext(ctx).Model(&model.OjContestRegistration{}).
		Select("id, contest_id").
		Where("user_id = ?", profileUserId).
		Order("id DESC").
		Limit(fetchN).
		Find(&regs).Error; err != nil {
		return nil, err
	}
	if len(regs) == 0 {
		return nil, nil
	}
	ids := make([]uint64, 0, len(regs))
	for _, reg := range regs {
		ids = append(ids, reg.ContestId)
	}

	// 2. 批量加载竞赛
	byId := make(map[uint64]model.OjContest, len(ids))
	if err := paging.SafeIn(paging.UniqueUint64s(ids), func(batch []uint64) error {
		var rows []model.OjContest
		if err := r.db.WithContext(ctx).
			Select("id, title, mode, status, start_at, end_at, register_type, visibility").
			Where("id IN ? AND status IN ?", batch, []int64{model.ContestStatusPublished, model.ContestStatusEnded}).
			Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			byId[rows[i].Id] = rows[i]
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// 3. 观众对私有赛的报名集合（仅当存在私有候选时查询）
	privateIds := make([]uint64, 0)
	for _, reg := range regs {
		c, ok := byId[reg.ContestId]
		if !ok {
			continue
		}
		if c.Visibility == model.ContestVisibilityPrivate {
			privateIds = append(privateIds, c.Id)
		}
	}
	viewerReg := map[uint64]bool{}
	if viewerUserId > 0 && len(privateIds) > 0 {
		var err error
		viewerReg, err = r.MapUserRegisteredContestIds(ctx, viewerUserId, privateIds)
		if err != nil {
			return nil, err
		}
	}

	// 4. 按报名序过滤可见并截断
	out := make([]model.OjContest, 0, limit)
	for _, reg := range regs {
		c, ok := byId[reg.ContestId]
		if !ok {
			continue
		}
		if c.Visibility == model.ContestVisibilityPrivate && !viewerReg[c.Id] {
			continue
		}
		out = append(out, c)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// ListContestRegistrationUserIds 列出全部报名用户（榜单用，按批查提交前先拿用户集合）。
func (r *Repo) ListContestRegistrationUserIds(ctx context.Context, contestId uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&model.OjContestRegistration{}).
		Where("contest_id = ?", contestId).
		Order("id ASC").
		Pluck("user_id", &ids).Error
	return ids, err
}

// ListContestSubmissionsForRank 拉取竞赛正式提交（计分用，显式列）。
func (r *Repo) ListContestSubmissionsForRank(ctx context.Context, contestId uint64) ([]model.OjSubmission, error) {
	var rows []model.OjSubmission
	err := r.db.WithContext(ctx).
		Select("id, user_id, problem_id, contest_id, contest_problem_id, submit_kind, status, verdict, time_ms, pass_count, total_count, created_at").
		Where("contest_id = ? AND submit_kind = ?", contestId, model.SubmitKindFormal).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}
