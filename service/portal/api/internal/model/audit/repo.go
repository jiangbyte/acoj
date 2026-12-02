package audit

import (
	"context"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/gmhash"
	"gorm.io/gorm"
)

// Repo 审计日志写入（与 system 共用表，同样串 SM3 链）。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) CreateLoginLog(ctx context.Context, row *LoginLog) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prev string
		_ = tx.Model(&LoginLog{}).Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		row.PrevHash = prev
		row.RowHash = gmhash.SM3HexString(strings.Join([]string{
			strconv.FormatUint(row.UserId, 10), row.Username, row.Ip, row.UserAgent,
			row.Result, row.Message, row.PrevHash,
		}, "|"))
		return tx.Create(row).Error
	})
}

func (r *Repo) CreateOperLog(ctx context.Context, row *OperLog) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prev string
		_ = tx.Model(&OperLog{}).Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		row.PrevHash = prev
		row.RowHash = gmhash.SM3HexString(strings.Join([]string{
			strconv.FormatUint(row.UserId, 10), row.Username, row.Module, row.Action,
			row.Method, row.Path, row.ReqBody, row.Ip, strconv.FormatInt(row.LatencyMs, 10),
			row.Result, row.Message, row.PrevHash,
		}, "|"))
		return tx.Create(row).Error
	})
}
