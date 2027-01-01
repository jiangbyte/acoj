// Package repo 提供 OJ 数据访问。
package repo

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repo OJ 数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) DB() *gorm.DB { return r.db }

func (r *Repo) WithDB(db *gorm.DB) *Repo { return &Repo{db: db} }

// CreateProblem 创建题目。
func (r *Repo) CreateProblem(ctx context.Context, row *model.OjProblem) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// SaveProblem 保存题目。
func (r *Repo) SaveProblem(ctx context.Context, row *model.OjProblem) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// FindProblemById 按主键查题目。
func (r *Repo) FindProblemById(ctx context.Context, id uint64) (*model.OjProblem, error) {
	var row model.OjProblem
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// FindProblemByKey 按题号查。
func (r *Repo) FindProblemByKey(ctx context.Context, key string) (*model.OjProblem, error) {
	var row model.OjProblem
	err := r.db.WithContext(ctx).Where("problem_key = ?", key).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// MapProblemsBriefByIds 按 ID 批量取题号/标题/难度，供提交与「我的题目」列表组装（禁止循环单查）。
func (r *Repo) MapProblemsBriefByIds(ctx context.Context, ids []uint64) (map[uint64]model.OjProblem, error) {
	out := make(map[uint64]model.OjProblem, len(ids))
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return out, nil
	}
	// 1. SafeIn 分批查询，只取列表需要的字段
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var rows []model.OjProblem
		if err := r.db.WithContext(ctx).
			Select("id, problem_key, title, difficulty").
			Where("id IN ?", batch).
			Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			out[rows[i].Id] = rows[i]
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteProblem 删除题目及相关样例/测例/标签。
func (r *Repo) DeleteProblem(ctx context.Context, id uint64) error {
	if id == 0 {
		return nil
	}
	return r.DeleteProblems(ctx, []uint64{id})
}

// DeleteProblems 批量删除题目及相关样例/测例/标签。
func (r *Repo) DeleteProblems(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return paging.SafeIn(ids, func(batch []uint64) error {
			if err := tx.Where("problem_id IN ?", batch).Delete(&model.OjSample{}).Error; err != nil {
				return err
			}
			if err := tx.Where("problem_id IN ?", batch).Delete(&model.OjTestcase{}).Error; err != nil {
				return err
			}
			if err := tx.Where("problem_id IN ?", batch).Delete(&model.OjProblemTag{}).Error; err != nil {
				return err
			}
			if err := tx.Where("problem_id IN ?", batch).Delete(&model.OjContestProblem{}).Error; err != nil {
				return err
			}
			return tx.Where("id IN ?", batch).Delete(&model.OjProblem{}).Error
		})
	})
}

// ProblemPageFilter 题目分页可选过滤条件。
type ProblemPageFilter struct {
	Title         string
	ProblemKey    string
	Status        *int64
	Visibility    *int64
	Difficulty    *int64
	CategoryId    *uint64
	TagName       string
	PublishedOnly bool // 仅已发布；门户题库再叠加 PublicOnly
	PublicOnly    bool // 仅公开；与 PublishedOnly 一起用于门户题库
}

// PageProblems 分页查题目（支持分类/标签过滤）。
func (r *Repo) PageProblems(ctx context.Context, page, pageSize int, f ProblemPageFilter) ([]model.OjProblem, int64, error) {
	// 1. 组装主表过滤；标签按名走 EXISTS，避免先拉全量再内存筛
	q := r.db.WithContext(ctx).Model(&model.OjProblem{})
	if f.PublishedOnly {
		q = q.Where("status = ?", model.ProblemStatusPublished)
	}
	if f.PublicOnly {
		q = q.Where("visibility = ?", model.ProblemVisibilityPublic)
	}
	if title := strings.TrimSpace(f.Title); title != "" {
		q = q.Where("title LIKE ?", "%"+title+"%")
	}
	if problemKey := strings.TrimSpace(f.ProblemKey); problemKey != "" {
		q = q.Where("problem_key LIKE ?", "%"+problemKey+"%")
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if f.Visibility != nil {
		q = q.Where("visibility = ?", *f.Visibility)
	}
	if f.Difficulty != nil {
		q = q.Where("difficulty = ?", *f.Difficulty)
	}
	if f.CategoryId != nil {
		q = q.Where("category_id = ?", *f.CategoryId)
	}
	if tag := strings.TrimSpace(f.TagName); tag != "" {
		q = q.Where(`EXISTS (
			SELECT 1 FROM oj_rel_problem_tag r
			JOIN oj_tag t ON t.id = r.tag_id
			WHERE r.problem_id = oj_problem.id AND t.name = ?
		)`, tag)
	}
	// 2. 先 count 再分页取列表
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjProblem
	err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

// ReplaceSamples 替换样例。
func (r *Repo) ReplaceSamples(ctx context.Context, problemId uint64, samples []model.OjSample) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("problem_id = ?", problemId).Delete(&model.OjSample{}).Error; err != nil {
			return err
		}
		if len(samples) == 0 {
			return nil
		}
		for i := range samples {
			samples[i].ProblemId = problemId
		}
		for _, batch := range paging.Chunk(samples, paging.WriteSize) {
			if err := tx.Create(&batch).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListSamples 列出样例。
func (r *Repo) ListSamples(ctx context.Context, problemId uint64) ([]model.OjSample, error) {
	var rows []model.OjSample
	err := r.db.WithContext(ctx).Where("problem_id = ?", problemId).Order("sort ASC, id ASC").Find(&rows).Error
	return rows, err
}

// ListTestcases 列出测例。
func (r *Repo) ListTestcases(ctx context.Context, problemId uint64, enabledOnly bool) ([]model.OjTestcase, error) {
	q := r.db.WithContext(ctx).Where("problem_id = ?", problemId)
	if enabledOnly {
		q = q.Where("enabled = ?", 1)
	}
	var rows []model.OjTestcase
	err := q.Order("sort ASC, id ASC").Find(&rows).Error
	return rows, err
}

// CountTestcases 统计测例数。
func (r *Repo) CountTestcases(ctx context.Context, problemIds []uint64) (map[uint64]int64, error) {
	out := map[uint64]int64{}
	if len(problemIds) == 0 {
		return out, nil
	}
	type row struct {
		ProblemId uint64
		Cnt       int64
	}
	if err := paging.SafeIn(problemIds, func(batch []uint64) error {
		var rows []row
		if err := r.db.WithContext(ctx).Model(&model.OjTestcase{}).
			Select("problem_id, COUNT(*) AS cnt").
			Where("problem_id IN ?", batch).
			Group("problem_id").
			Scan(&rows).Error; err != nil {
			return err
		}
		for _, x := range rows {
			out[x.ProblemId] = x.Cnt
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// SaveTestcase 保存测例。
func (r *Repo) SaveTestcase(ctx context.Context, row *model.OjTestcase) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// CreateTestcase 创建测例。
func (r *Repo) CreateTestcase(ctx context.Context, row *model.OjTestcase) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// CreateTestcases 批量创建测例。
func (r *Repo) CreateTestcases(ctx context.Context, rows []model.OjTestcase) error {
	if len(rows) == 0 {
		return nil
	}
	for _, batch := range paging.Chunk(rows, paging.WriteSize) {
		if err := r.db.WithContext(ctx).Create(&batch).Error; err != nil {
			return err
		}
	}
	return nil
}

// FindTestcase 查测例。
func (r *Repo) FindTestcase(ctx context.Context, id uint64) (*model.OjTestcase, error) {
	var row model.OjTestcase
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// DeleteTestcase 删除测例。
func (r *Repo) DeleteTestcase(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.OjTestcase{}).Error
}

// BumpSyncVersion 递增同步版本。
func (r *Repo) BumpSyncVersion(ctx context.Context, problemId uint64) error {
	return r.db.WithContext(ctx).Model(&model.OjProblem{}).Where("id = ?", problemId).
		Updates(map[string]any{"sync_version": gorm.Expr("sync_version + 1")}).Error
}

// PageCategories 分页查分类，并附带引用题目数。
func (r *Repo) PageCategories(ctx context.Context, page, pageSize int, name string) ([]model.OjCategory, map[uint64]int64, int64, error) {
	// 1. 按名模糊过滤并分页
	q := r.db.WithContext(ctx).Model(&model.OjCategory{})
	if name = strings.TrimSpace(name); name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, 0, err
	}
	var rows []model.OjCategory
	if err := q.Order("sort ASC, id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, nil, 0, err
	}
	// 2. 批量统计当前页分类被题目引用次数
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.Id)
	}
	refCounts, err := r.CountProblemsByCategoryIds(ctx, ids)
	if err != nil {
		return nil, nil, 0, err
	}
	return rows, refCounts, total, nil
}

// CreateCategory 创建分类。
func (r *Repo) CreateCategory(ctx context.Context, row *model.OjCategory) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// SaveCategory 保存分类。
func (r *Repo) SaveCategory(ctx context.Context, row *model.OjCategory) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// FindCategoryById 按主键查分类。
func (r *Repo) FindCategoryById(ctx context.Context, id uint64) (*model.OjCategory, error) {
	var row model.OjCategory
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// FindCategoryByName 按名查分类。
func (r *Repo) FindCategoryByName(ctx context.Context, name string) (*model.OjCategory, error) {
	var row model.OjCategory
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// CountProblemsByCategory 统计引用某分类的题目数。
func (r *Repo) CountProblemsByCategory(ctx context.Context, categoryId uint64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.OjProblem{}).Where("category_id = ?", categoryId).Count(&n).Error
	return n, err
}

// CountProblemsByCategoryIds 批量统计各分类被题目引用次数。
func (r *Repo) CountProblemsByCategoryIds(ctx context.Context, ids []uint64) (map[uint64]int64, error) {
	out := make(map[uint64]int64, len(ids))
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return out, nil
	}
	type agg struct {
		CategoryId uint64 `gorm:"column:category_id"`
		Cnt        int64  `gorm:"column:cnt"`
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var aggs []agg
		if err := r.db.WithContext(ctx).Model(&model.OjProblem{}).
			Select("category_id, COUNT(*) AS cnt").
			Where("category_id IN ?", batch).
			Group("category_id").
			Find(&aggs).Error; err != nil {
			return err
		}
		for _, a := range aggs {
			out[a.CategoryId] = a.Cnt
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteCategory 删除分类（调用方需先确认无题目引用）。
func (r *Repo) DeleteCategory(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.OjCategory{}).Error
}

// DeleteCategories 批量删除分类（调用方需先确认无题目引用）。
func (r *Repo) DeleteCategories(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		if err := r.db.WithContext(ctx).Where("id IN ?", batch).Delete(&model.OjCategory{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// MapCategoryNamesByIds 按 ID 批量取分类名。
func (r *Repo) MapCategoryNamesByIds(ctx context.Context, ids []uint64) (map[uint64]string, error) {
	out := make(map[uint64]string, len(ids))
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return out, nil
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var rows []model.OjCategory
		if err := r.db.WithContext(ctx).Select("id, name").Where("id IN ?", batch).Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			out[rows[i].Id] = rows[i].Name
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// ListCategories 全量分类（门户筛选用，按 sort）。
func (r *Repo) ListCategories(ctx context.Context) ([]model.OjCategory, error) {
	var rows []model.OjCategory
	err := r.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error
	return rows, err
}

// PageTags 分页查标签，并附带引用题目数。
func (r *Repo) PageTags(ctx context.Context, page, pageSize int, name string) ([]model.OjTag, map[uint64]int64, int64, error) {
	// 1. 按名模糊过滤并分页
	q := r.db.WithContext(ctx).Model(&model.OjTag{})
	if name = strings.TrimSpace(name); name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, 0, err
	}
	var rows []model.OjTag
	if err := q.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, nil, 0, err
	}
	// 2. 批量统计当前页标签被题目引用次数
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.Id)
	}
	refCounts, err := r.CountProblemTagsByTagIds(ctx, ids)
	if err != nil {
		return nil, nil, 0, err
	}
	return rows, refCounts, total, nil
}

// CreateTag 创建标签。
func (r *Repo) CreateTag(ctx context.Context, row *model.OjTag) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// SaveTag 保存标签。
func (r *Repo) SaveTag(ctx context.Context, row *model.OjTag) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// FindTagById 按主键查标签。
func (r *Repo) FindTagById(ctx context.Context, id uint64) (*model.OjTag, error) {
	var row model.OjTag
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// FindTagByName 按名查标签。
func (r *Repo) FindTagByName(ctx context.Context, name string) (*model.OjTag, error) {
	var row model.OjTag
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// CountProblemTagsByTag 统计引用某标签的题目数。
func (r *Repo) CountProblemTagsByTag(ctx context.Context, tagId uint64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.OjProblemTag{}).Where("tag_id = ?", tagId).Count(&n).Error
	return n, err
}

// CountProblemTagsByTagIds 批量统计各标签被题目引用次数。
func (r *Repo) CountProblemTagsByTagIds(ctx context.Context, ids []uint64) (map[uint64]int64, error) {
	out := make(map[uint64]int64, len(ids))
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return out, nil
	}
	type agg struct {
		TagId uint64 `gorm:"column:tag_id"`
		Cnt   int64  `gorm:"column:cnt"`
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var aggs []agg
		if err := r.db.WithContext(ctx).Model(&model.OjProblemTag{}).
			Select("tag_id, COUNT(*) AS cnt").
			Where("tag_id IN ?", batch).
			Group("tag_id").
			Find(&aggs).Error; err != nil {
			return err
		}
		for _, a := range aggs {
			out[a.TagId] = a.Cnt
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// MapTagNamesByIds 按 ID 批量取标签名。
func (r *Repo) MapTagNamesByIds(ctx context.Context, ids []uint64) (map[uint64]string, error) {
	out := make(map[uint64]string, len(ids))
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return out, nil
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		var rows []model.OjTag
		if err := r.db.WithContext(ctx).Select("id, name").Where("id IN ?", batch).Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			out[rows[i].Id] = rows[i].Name
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteTag 删除无引用标签（调用方需先确认无题目引用）。
func (r *Repo) DeleteTag(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.OjTag{}).Error
}

// DeleteTags 批量删除无引用标签。
func (r *Repo) DeleteTags(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(batch []uint64) error {
		if err := r.db.WithContext(ctx).Where("id IN ?", batch).Delete(&model.OjTag{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

/**
 * 管理端重测：正式 AC 回退通过数，清空分点并重置为 pending。
 */
func (r *Repo) ResetSubmissionForRejudge(ctx context.Context, id uint64) error {
	n, err := r.ResetSubmissionsForRejudge(ctx, []uint64{id})
	if err != nil {
		return err
	}
	if n == 0 {
		return errorx.New(404, "提交不存在")
	}
	return nil
}

/**
 * 批量重测：按 ID 升序锁定后一次回退 AC、清分点并重置，禁止循环单查。
 */
func (r *Repo) ResetSubmissionsForRejudge(ctx context.Context, ids []uint64) (int, error) {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return 0, nil
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	resetN := 0
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []model.OjSubmission
		if err := paging.SafeIn(ids, func(batch []uint64) error {
			var part []model.OjSubmission
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id IN ?", batch).
				Order("id ASC").
				Find(&part).Error; err != nil {
				return err
			}
			rows = append(rows, part...)
			return nil
		}); err != nil {
			return err
		}
		if len(rows) != len(ids) {
			return errorx.New(404, "提交不存在")
		}
		acceptDec := make(map[uint64]int64)
		for i := range rows {
			row := rows[i]
			if row.SubmitKind == model.SubmitKindFormal && row.ContestId == 0 && row.Verdict == model.VerdictAC {
				acceptDec[row.ProblemId]++
			}
		}
		problemIds := make([]uint64, 0, len(acceptDec))
		for pid := range acceptDec {
			problemIds = append(problemIds, pid)
		}
		sort.Slice(problemIds, func(i, j int) bool { return problemIds[i] < problemIds[j] })
		for _, pid := range problemIds {
			dec := acceptDec[pid]
			if err := tx.Model(&model.OjProblem{}).Where("id = ?", pid).
				Updates(map[string]any{"accept_count": gorm.Expr("CASE WHEN accept_count > ? THEN accept_count - ? ELSE 0 END", dec, dec)}).Error; err != nil {
				return err
			}
		}
		if err := paging.SafeIn(ids, func(batch []uint64) error {
			if err := tx.Where("submission_id IN ?", batch).Delete(&model.OjSubmissionCase{}).Error; err != nil {
				return err
			}
			updates := map[string]any{
				"status":            model.SubmissionPending,
				"verdict":           model.VerdictPending,
				"time_ms":           0,
				"memory_kb":         0,
				"pass_count":        0,
				"total_count":       0,
				"judge_message":     "",
				"judge_lease_until": nil,
				"sandbox_job_id":    nil, "sandbox_request": nil, "sandbox_result": nil,
				"sandbox_failures": 0, "sandbox_retry_at": nil, "sandbox_dead_letter": false,
			}
			return tx.Model(&model.OjSubmission{}).Where("id IN ?", batch).Updates(updates).Error
		}); err != nil {
			return err
		}
		resetN = len(rows)
		return nil
	})
	return resetN, err
}

// ListTags 全量标签（门户/后台筛选用）。
func (r *Repo) ListTags(ctx context.Context) ([]model.OjTag, error) {
	var rows []model.OjTag
	err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error
	return rows, err
}

// EnsureTags 按名确保标签存在并返回 ID。
func (r *Repo) EnsureTags(ctx context.Context, names []string) ([]uint64, error) {
	clean := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		clean = append(clean, name)
	}
	clean = paging.UniqueStrings(clean)
	if len(clean) == 0 {
		return nil, nil
	}
	byName := make(map[string]uint64, len(clean))
	if err := paging.SafeIn(clean, func(batch []string) error {
		var rows []model.OjTag
		if err := r.db.WithContext(ctx).Where("name IN ?", batch).Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			byName[rows[i].Name] = rows[i].Id
		}
		return nil
	}); err != nil {
		return nil, err
	}
	missing := make([]model.OjTag, 0)
	for _, name := range clean {
		if _, ok := byName[name]; !ok {
			missing = append(missing, model.OjTag{Name: name})
		}
	}
	if len(missing) > 0 {
		for _, batch := range paging.Chunk(missing, paging.WriteSize) {
			if err := r.db.WithContext(ctx).Create(&batch).Error; err != nil {
				return nil, err
			}
		}
		if err := paging.SafeIn(clean, func(batch []string) error {
			var rows []model.OjTag
			if err := r.db.WithContext(ctx).Where("name IN ?", batch).Find(&rows).Error; err != nil {
				return err
			}
			for i := range rows {
				byName[rows[i].Name] = rows[i].Id
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	ids := make([]uint64, 0, len(clean))
	for _, name := range clean {
		id, ok := byName[name]
		if !ok || id == 0 {
			return nil, errorx.New(500, "标签写入失败")
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ReplaceProblemTags 替换题目标签。
func (r *Repo) ReplaceProblemTags(ctx context.Context, problemId uint64, tagIds []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("problem_id = ?", problemId).Delete(&model.OjProblemTag{}).Error; err != nil {
			return err
		}
		if len(tagIds) == 0 {
			return nil
		}
		rows := make([]model.OjProblemTag, 0, len(tagIds))
		for _, tid := range tagIds {
			rows = append(rows, model.OjProblemTag{ProblemId: problemId, TagId: tid})
		}
		for _, batch := range paging.Chunk(rows, paging.WriteSize) {
			if err := tx.Create(&batch).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListTagNames 题目的标签名。
func (r *Repo) ListTagNames(ctx context.Context, problemId uint64) ([]string, error) {
	if problemId == 0 {
		return nil, nil
	}
	m, err := r.MapTagNamesByProblemIds(ctx, []uint64{problemId})
	if err != nil {
		return nil, err
	}
	return m[problemId], nil
}

// MapTagNamesByProblemIds 按题目批量取标签名，禁止循环单查。
func (r *Repo) MapTagNamesByProblemIds(ctx context.Context, problemIds []uint64) (map[uint64][]string, error) {
	out := make(map[uint64][]string, len(problemIds))
	problemIds = paging.UniqueUint64s(problemIds)
	if len(problemIds) == 0 {
		return out, nil
	}
	type row struct {
		ProblemId uint64 `gorm:"column:problem_id"`
		Name      string `gorm:"column:name"`
	}
	if err := paging.SafeIn(problemIds, func(batch []uint64) error {
		var rows []row
		if err := r.db.WithContext(ctx).Table("oj_tag t").
			Select("r.problem_id, t.name").
			Joins("JOIN oj_rel_problem_tag r ON r.tag_id = t.id").
			Where("r.problem_id IN ?", batch).
			Order("t.id ASC").
			Scan(&rows).Error; err != nil {
			return err
		}
		for _, x := range rows {
			out[x.ProblemId] = append(out[x.ProblemId], x.Name)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSubmission 创建提交。
func (r *Repo) CreateSubmission(ctx context.Context, row *model.OjSubmission) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		create := tx
		if row.RequestId != nil {
			create = create.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "user_id"}, {Name: "request_id"}}, DoNothing: true,
			})
		}
		result := create.Create(row)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 && row.RequestId != nil {
			previous, err := r.WithDB(tx).FindSubmissionRequest(ctx, row.UserId, *row.RequestId, row.RequestDigest)
			if err != nil {
				return err
			}
			if previous == nil {
				return errorx.New(503, "提交状态暂不可确认，请重试")
			}
			*row = *previous
			return nil
		}
		if row.SubmitKind == model.SubmitKindFormal && row.ContestId == 0 {
			return tx.Model(&model.OjProblem{}).Where("id = ?", row.ProblemId).
				Updates(map[string]any{"submit_count": gorm.Expr("submit_count + 1")}).Error
		}
		return nil
	})
}

// FindSubmission 查提交（含源码，详情场景）。
func (r *Repo) FindSubmission(ctx context.Context, id uint64) (*model.OjSubmission, error) {
	var row model.OjSubmission
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// FindSubmissionBrief 查提交摘要（不含源码，工作台结果轮询用）。
func (r *Repo) FindSubmissionBrief(ctx context.Context, id uint64) (*model.OjSubmission, error) {
	var row model.OjSubmission
	err := r.db.WithContext(ctx).Select(submissionPageColumns).Where("id = ?", id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// ListSubmissionVerdicts 仅取测点 verdict，供服务端聚合统计。
func (r *Repo) ListSubmissionVerdicts(ctx context.Context, submissionId uint64) ([]string, error) {
	var rows []model.OjSubmissionCase
	err := r.db.WithContext(ctx).
		Select("verdict").
		Where("submission_id = ?", submissionId).
		Order("id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, c := range rows {
		out = append(out, c.Verdict)
	}
	return out, nil
}

// 提交列表字段：显式列清单，避免把 source_code 大字段拉进分页结果。
const submissionPageColumns = "id, user_id, problem_id, contest_id, contest_problem_id, language, submit_kind, source_public, status, verdict, time_ms, memory_kb, pass_count, total_count, judge_message, created_at, updated_at"

// CountUserFormalStats 统计用户练习正式提交数与 AC 数（公开主页；不含竞赛提交）。
func (r *Repo) CountUserFormalStats(ctx context.Context, userId uint64) (submitCount, acceptCount int64, err error) {
	if userId == 0 {
		return 0, 0, nil
	}
	db := r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Where("user_id = ? AND submit_kind = ? AND contest_id = 0", userId, model.SubmitKindFormal)
	if err = db.Count(&submitCount).Error; err != nil {
		return 0, 0, err
	}
	if err = r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Where("user_id = ? AND submit_kind = ? AND contest_id = 0 AND verdict = ?", userId, model.SubmitKindFormal, "AC").
		Count(&acceptCount).Error; err != nil {
		return 0, 0, err
	}
	return submitCount, acceptCount, nil
}

// MapUserAcceptedProblemIds 批量判断用户是否曾通过练习正式提交。
func (r *Repo) MapUserAcceptedProblemIds(ctx context.Context, userId uint64, problemIds []uint64) (map[uint64]bool, error) {
	out := make(map[uint64]bool, len(problemIds))
	if userId == 0 {
		return out, nil
	}
	problemIds = paging.UniqueUint64s(problemIds)
	if err := paging.SafeIn(problemIds, func(batch []uint64) error {
		var accepted []uint64
		if err := r.db.WithContext(ctx).Model(&model.OjSubmission{}).
			Where("user_id = ? AND contest_id = 0 AND submit_kind = ? AND verdict = ? AND problem_id IN ?",
				userId, model.SubmitKindFormal, model.VerdictAC, batch).
			Distinct().
			Pluck("problem_id", &accepted).Error; err != nil {
			return err
		}
		for _, problemId := range accepted {
			out[problemId] = true
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// UserAttemptedProblem 用户做过的题库题（含是否 AC）。
type UserAttemptedProblem struct {
	ProblemId uint64
	Accepted  bool
	LastId    uint64
}

// PageUserAttemptedProblems 分页：题库正式提交按题去重，最近活动序；accepted=是否曾 AC。
func (r *Repo) PageUserAttemptedProblems(ctx context.Context, userId uint64, page, pageSize int) ([]UserAttemptedProblem, int64, error) {
	if userId == 0 {
		return nil, 0, nil
	}
	where := "user_id = ? AND submit_kind = ? AND contest_id = 0"

	// 1. 去重题数（COUNT DISTINCT，避免 Distinct+Count 语义漂移）
	var total int64
	if err := r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Select("COUNT(DISTINCT problem_id)").
		Where(where, userId, model.SubmitKindFormal).
		Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return nil, 0, nil
	}

	// 2. 聚合分页：最近提交 id 降序；accepted 用 MAX(verdict=AC)
	type aggRow struct {
		ProblemId uint64 `gorm:"column:problem_id"`
		LastId    uint64 `gorm:"column:last_id"`
		Accepted  int64  `gorm:"column:accepted"`
	}
	var aggs []aggRow
	err := r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Select("problem_id, MAX(id) AS last_id, MAX(CASE WHEN verdict = ? THEN 1 ELSE 0 END) AS accepted", model.VerdictAC).
		Where(where, userId, model.SubmitKindFormal).
		Group("problem_id").
		Order("last_id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&aggs).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]UserAttemptedProblem, 0, len(aggs))
	for _, a := range aggs {
		out = append(out, UserAttemptedProblem{
			ProblemId: a.ProblemId,
			Accepted:  a.Accepted > 0,
			LastId:    a.LastId,
		})
	}
	return out, total, nil
}

// UserAcceptedProblem 用户最近通过题预览行。
type UserAcceptedProblem struct {
	ProblemId uint64
	Language  string
}

// ListUserRecentAcceptedProblems 按最近 AC 去重取题目预览；limit 有上限，禁止当全量列表。
func (r *Repo) ListUserRecentAcceptedProblems(ctx context.Context, userId uint64, limit int) ([]UserAcceptedProblem, error) {
	if userId == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 6
	}
	if limit > 20 {
		limit = 20
	}

	// 1. 每题取最近一次正式 AC 的提交 id
	type aggRow struct {
		ProblemId uint64 `gorm:"column:problem_id"`
		LastId    uint64 `gorm:"column:last_id"`
	}
	var aggs []aggRow
	err := r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Select("problem_id, MAX(id) AS last_id").
		Where("user_id = ? AND submit_kind = ? AND contest_id = 0 AND verdict = ?", userId, model.SubmitKindFormal, model.VerdictAC).
		Group("problem_id").
		Order("last_id DESC").
		Limit(limit).
		Scan(&aggs).Error
	if err != nil || len(aggs) == 0 {
		return nil, err
	}

	// 2. 一次 IN 取这些提交的 language，禁止循环单查
	lastIds := make([]uint64, 0, len(aggs))
	for _, a := range aggs {
		lastIds = append(lastIds, a.LastId)
	}
	var subs []model.OjSubmission
	if err := paging.SafeIn(lastIds, func(batch []uint64) error {
		var part []model.OjSubmission
		if err := r.db.WithContext(ctx).
			Select("id, problem_id, language").
			Where("id IN ?", batch).
			Find(&part).Error; err != nil {
			return err
		}
		subs = append(subs, part...)
		return nil
	}); err != nil {
		return nil, err
	}
	langByProblem := make(map[uint64]string, len(subs))
	for _, s := range subs {
		langByProblem[s.ProblemId] = s.Language
	}

	// 3. 按最近 AC 顺序组装
	out := make([]UserAcceptedProblem, 0, len(aggs))
	for _, a := range aggs {
		out = append(out, UserAcceptedProblem{
			ProblemId: a.ProblemId,
			Language:  langByProblem[a.ProblemId],
		})
	}
	return out, nil
}

// SubmissionDayCount 某日正式练习提交次数。
type SubmissionDayCount struct {
	Date  string // YYYY-MM-DD
	Count int64
}

// CountFormalPracticeSubmissionsByDay 题库正式提交按日聚合（半开区间 [from, toExclusive)）。
func (r *Repo) CountFormalPracticeSubmissionsByDay(ctx context.Context, userId uint64, from, toExclusive time.Time) ([]SubmissionDayCount, error) {
	if userId == 0 || !toExclusive.After(from) {
		return nil, nil
	}
	type row struct {
		Day string `gorm:"column:day"`
		Cnt int64  `gorm:"column:cnt"`
	}
	var rows []row
	// DATE() 依赖连接时区；数据库时区与业务本地日对齐
	err := r.db.WithContext(ctx).Model(&model.OjSubmission{}).
		Select("DATE(created_at) AS day, COUNT(*) AS cnt").
		Where("user_id = ? AND submit_kind = ? AND contest_id = 0 AND created_at >= ? AND created_at < ?",
			userId, model.SubmitKindFormal, from, toExclusive).
		Group("DATE(created_at)").
		Order("day ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]SubmissionDayCount, 0, len(rows))
	for _, it := range rows {
		day := strings.TrimSpace(it.Day)
		if day == "" {
			continue
		}
		// PostgreSQL DATE 扫成 time 字符串时可能带时间，只取日期段
		if len(day) > 10 {
			day = day[:10]
		}
		out = append(out, SubmissionDayCount{Date: day, Count: it.Cnt})
	}
	return out, nil
}

// SubmissionPageFilter 提交分页过滤条件。
type SubmissionPageFilter struct {
	UserId     *uint64
	ProblemId  *uint64
	Language   string
	Verdict    string
	SubmitKind *int64
	// Source：problem=仅练习；contest=仅竞赛；空=不限。
	Source string
	// ContestId：指定竞赛；与 Source=problem 互斥时以 ContestId 为准。
	ContestId *uint64
}

// PageSubmissions 分页提交（可按用户/题目/语言/结果/类型/来源/竞赛过滤；不含源码）。
func (r *Repo) PageSubmissions(ctx context.Context, page, pageSize int, filter SubmissionPageFilter) ([]model.OjSubmission, int64, error) {
	// 1. 组装过滤条件
	q := r.db.WithContext(ctx).Model(&model.OjSubmission{})
	if filter.UserId != nil {
		q = q.Where("user_id = ?", *filter.UserId)
	}
	if filter.ProblemId != nil {
		q = q.Where("problem_id = ?", *filter.ProblemId)
	}
	if language := strings.TrimSpace(filter.Language); language != "" {
		q = q.Where("language = ?", language)
	}
	if verdict := strings.TrimSpace(filter.Verdict); verdict != "" {
		q = q.Where("verdict = ?", verdict)
	}
	if filter.SubmitKind != nil {
		q = q.Where("submit_kind = ?", *filter.SubmitKind)
	}
	if filter.ContestId != nil {
		q = q.Where("contest_id = ?", *filter.ContestId)
	} else {
		switch model.ParseSubmitSourceFilter(filter.Source) {
		case model.SubmitSourceProblem:
			q = q.Where("contest_id = 0")
		case model.SubmitSourceContest:
			q = q.Where("contest_id > 0")
		}
	}
	// 2. 先 count 再分页取列表（不含源码）
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.OjSubmission
	err := q.Select(submissionPageColumns).
		Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error
	return rows, total, err
}

// ListSubmissionCases 列出分点。
func (r *Repo) ListSubmissionCases(ctx context.Context, submissionId uint64) ([]model.OjSubmissionCase, error) {
	var rows []model.OjSubmissionCase
	err := r.db.WithContext(ctx).Where("submission_id = ?", submissionId).Order("id ASC").Find(&rows).Error
	return rows, err
}

// CreateJudgeTask 创建判题任务。
func (r *Repo) CreateJudgeTask(ctx context.Context, row *model.OjJudgeTask) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// FindJudgeTaskBySandboxId 按沙箱任务 ID 查。
func (r *Repo) FindJudgeTaskBySandboxId(ctx context.Context, sandboxTaskId string) (*model.OjJudgeTask, error) {
	var row model.OjJudgeTask
	err := r.db.WithContext(ctx).Where("sandbox_task_id = ?", sandboxTaskId).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &row, err
}

// SaveJudgeTask 保存判题任务。
func (r *Repo) SaveJudgeTask(ctx context.Context, row *model.OjJudgeTask) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// CreateImportJob 创建导入任务。
func (r *Repo) CreateImportJob(ctx context.Context, row *model.OjImportJob) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// SaveImportJob 保存导入任务。
func (r *Repo) SaveImportJob(ctx context.Context, row *model.OjImportJob) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// ErrNotFound 便捷错误。
func ErrNotFound(msg string) error {
	return errorx.New(404, msg)
}
