package config

import (
	"context"

	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/appcfg"
)

// Repo 只读加载系统配置（portal 复用同一张 sys_config）。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

// ListEnabled 列出启用配置，供 AppConfig 缓存装载。
func (r *Repo) ListEnabled(ctx context.Context) ([]appcfg.Item, error) {
	var rows []SysConfig
	err := r.db.WithContext(ctx).
		Select("config_key", "config_value", "value_type", "group_name", "status").
		Where("status = ?", 1).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]appcfg.Item, 0, len(rows))
	for i := range rows {
		out = append(out, appcfg.Item{
			ConfigKey:   rows[i].ConfigKey,
			ConfigValue: rows[i].ConfigValue,
			ValueType:   rows[i].ValueType,
			GroupName:   rows[i].GroupName,
			Status:      rows[i].Status,
		})
	}
	return out, nil
}
