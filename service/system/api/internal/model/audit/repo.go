package audit

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MaxExportRows 单次审计导出上限，防止拖库。
const MaxExportRows = 10000

// Repo 审计日志数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

// CreateLoginLog 写入登录审计并串 SM3 哈希链。
func (r *Repo) CreateLoginLog(ctx context.Context, row *LoginLog) error {
	return r.withCtx(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 锁链尖再取 prev，防并发断链
		var prev string
		_ = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&LoginLog{}).
			Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		row.PrevHash = prev
		// 2. 计算本行摘要并插入
		sealLogin(row)
		return tx.Create(row).Error
	})
}

// CreateOperLog 写入操作审计并串 SM3 哈希链。
func (r *Repo) CreateOperLog(ctx context.Context, row *OperLog) error {
	return r.withCtx(ctx).Transaction(func(tx *gorm.DB) error {
		var prev string
		_ = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&OperLog{}).
			Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		row.PrevHash = prev
		sealOper(row)
		return tx.Create(row).Error
	})
}

// CheckIntegrity 抽检最近 limit 条审计哈希链（按 id 升序校验 prev→row）。
func (r *Repo) CheckIntegrity(ctx context.Context, limit int) IntegrityResult {
	if limit <= 0 {
		limit = 200
	}
	res := IntegrityResult{LoginOK: true, OperOK: true}
	var logins []LoginLog
	_ = r.withCtx(ctx).Order("id desc").Limit(limit).Find(&logins).Error
	// 反转为 id 升序
	for i, j := 0, len(logins)-1; i < j; i, j = i+1, j-1 {
		logins[i], logins[j] = logins[j], logins[i]
	}
	res.LoginChecked = len(logins)
	var expectPrev string
	if len(logins) > 0 {
		// 链首 prev 可为空（历史数据）或指向更早记录；仅校验本批内部衔接与行摘要
		expectPrev = logins[0].PrevHash
	}
	for _, row := range logins {
		if row.PrevHash != expectPrev || !verifyLoginRow(&row) {
			res.LoginOK = false
			break
		}
		expectPrev = row.RowHash
	}

	var opers []OperLog
	_ = r.withCtx(ctx).Order("id desc").Limit(limit).Find(&opers).Error
	for i, j := 0, len(opers)-1; i < j; i, j = i+1, j-1 {
		opers[i], opers[j] = opers[j], opers[i]
	}
	res.OperChecked = len(opers)
	expectPrev = ""
	if len(opers) > 0 {
		expectPrev = opers[0].PrevHash
	}
	for _, row := range opers {
		if row.PrevHash != expectPrev || !verifyOperRow(&row) {
			res.OperOK = false
			break
		}
		expectPrev = row.RowHash
	}
	res.Message = formatIntegrityMsg(res)
	return res
}

func (r *Repo) PageLoginLogs(ctx context.Context, username, result string, offset, limit int) ([]LoginLog, int64, error) {
	q := r.withCtx(ctx).Model(&LoginLog{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []LoginLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) PageOperLogs(ctx context.Context, username, module, result string, offset, limit int) ([]OperLog, int64, error) {
	q := r.withCtx(ctx).Model(&OperLog{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if module != "" {
		q = q.Where("module = ?", module)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []OperLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// PageLoginLogsByUserId 按用户 ID 精确查登录日志；个人中心专用，ID 不可变、不受改名影响。
func (r *Repo) PageLoginLogsByUserId(ctx context.Context, userId uint64, result string, offset, limit int) ([]LoginLog, int64, error) {
	q := r.withCtx(ctx).Model(&LoginLog{}).Where("user_id = ?", userId)
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []LoginLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// PageOperLogsByUserId 按用户 ID 精确查操作日志；个人中心专用，ID 不可变、不受改名影响。
func (r *Repo) PageOperLogsByUserId(ctx context.Context, userId uint64, module, result string, offset, limit int) ([]OperLog, int64, error) {
	q := r.withCtx(ctx).Model(&OperLog{}).Where("user_id = ?", userId)
	if module != "" {
		q = q.Where("module = ?", module)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []OperLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// ListLoginLogsForExport 按时间窗导出登录日志（半开区间），最多 MaxExportRows。
func (r *Repo) ListLoginLogsForExport(ctx context.Context, username, result string, from, to time.Time, limit int) ([]LoginLog, error) {
	if limit <= 0 || limit > MaxExportRows {
		limit = MaxExportRows
	}
	q := r.withCtx(ctx).Model(&LoginLog{}).
		Select("id", "user_id", "username", "ip", "user_agent", "result", "message", "created_at").
		Where("created_at >= ? AND created_at < ?", from, to)
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var list []LoginLog
	err := q.Order("created_at desc").Limit(limit).Find(&list).Error
	return list, err
}

// ListOperLogsForExport 按时间窗导出操作日志（半开区间），最多 MaxExportRows。
func (r *Repo) ListOperLogsForExport(ctx context.Context, username, module, result string, from, to time.Time, limit int) ([]OperLog, error) {
	if limit <= 0 || limit > MaxExportRows {
		limit = MaxExportRows
	}
	q := r.withCtx(ctx).Model(&OperLog{}).
		Select("id", "user_id", "username", "module", "action", "method", "path", "req_body", "ip", "latency_ms", "result", "message", "created_at").
		Where("created_at >= ? AND created_at < ?", from, to)
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if module != "" {
		q = q.Where("module = ?", module)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var list []OperLog
	err := q.Order("created_at desc").Limit(limit).Find(&list).Error
	return list, err
}
