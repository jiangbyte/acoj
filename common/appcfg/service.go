package appcfg

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/syncx"
)

const (
	// genKey 配置代际；Invalidate 时 INCR，使旧缓存键立即失效。
	genKey = "config:app:gen"
	// cacheKeyPrefix + gen → 全量启用配置 JSON；TTL 仅作兜底，正常靠 gen 推进。
	cacheKeyPrefix = "config:app:v:"
	// legacyCacheKey 兼容旧版单键缓存，启动后逐步淘汰。
	legacyCacheKey = "config:app"
)

// Item 缓存中的单条配置。
type Item struct {
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ValueType   string `json:"value_type"`
	GroupName   string `json:"group_name"`
	Status      int64  `json:"status"`
}

// Loader 从持久化加载启用配置。
type Loader interface {
	ListEnabled(ctx context.Context) ([]Item, error)
}

// Service 带 Redis 短缓存的应用配置读取（system/portal 共用同一 Redis 键空间）。
type Service struct {
	rdb      *redis.Redis
	loader   Loader
	cacheTTL time.Duration
	flight   syncx.SingleFlight
}

// New 创建配置服务；cacheTTL 建议 60s（仅兜底，写路径靠 Invalidate 立刻失效）。
func New(rdb *redis.Redis, loader Loader, cacheTTL time.Duration) *Service {
	if cacheTTL <= 0 {
		cacheTTL = 60 * time.Second
	}
	return &Service{rdb: rdb, loader: loader, cacheTTL: cacheTTL, flight: syncx.NewSingleFlight()}
}

// View 是同一代际配置的只读快照，供一次业务流程复用。
type View struct {
	items map[string]Item
}

func (s *Service) Snapshot(ctx context.Context) *View {
	items, err := s.load(ctx)
	if err != nil {
		return &View{items: map[string]Item{}}
	}
	return &View{items: items}
}

func (v *View) GetString(key, def string) string {
	if v == nil {
		return def
	}
	item, ok := v.items[key]
	if !ok || item.Status != 1 || item.ConfigValue == "" {
		return def
	}
	return item.ConfigValue
}

func (v *View) GetInt(key string, def int) int {
	raw := v.GetString(key, "")
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return n
}

func (v *View) GetBool(key string, def bool) bool {
	raw := v.GetString(key, "")
	switch raw {
	case "true", "1":
		return true
	case "false", "0":
		return false
	default:
		return def
	}
}

// GetString 读取字符串配置；缺失或停用时返回 def。
func (s *Service) GetString(ctx context.Context, key, def string) string {
	m, err := s.load(ctx)
	if err != nil {
		return def
	}
	item, ok := m[key]
	if !ok || item.Status != 1 || item.ConfigValue == "" {
		return def
	}
	return item.ConfigValue
}

// GetInt 读取整型配置；解析失败或缺失时返回 def。
func (s *Service) GetInt(ctx context.Context, key string, def int) int {
	raw := s.GetString(ctx, key, "")
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return n
}

// GetBool 读取布尔配置；支持 true/false/1/0，解析失败或缺失时返回 def。
func (s *Service) GetBool(ctx context.Context, key string, def bool) bool {
	raw := s.GetString(ctx, key, "")
	if raw == "" {
		return def
	}
	switch raw {
	case "true", "1":
		return true
	case "false", "0":
		return false
	default:
		return def
	}
}

// ListByKeys 按 key 列表取启用项（保持 keys 顺序）；未命中的跳过。
func (s *Service) ListByKeys(ctx context.Context, keys []string) ([]Item, error) {
	m, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(keys))
	for _, k := range keys {
		item, ok := m[k]
		if !ok || item.Status != 1 {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Invalidate 推进配置代际，使所有应用下次读取必 miss 并回源 DB。
// 并发「读旧库再回写」只会写到旧 gen 键，不会污染新代际。
func (s *Service) Invalidate(ctx context.Context) error {
	// 1. 读当前 gen，便于清理旧缓存键
	oldGen, _ := s.currentGen(ctx)

	// 2. 推进代际（原子）
	if _, err := s.rdb.IncrCtx(ctx, genKey); err != nil {
		return err
	}

	// 3. 清理旧键与遗留单键，缩短脏数据存活
	_, _ = s.rdb.DelCtx(ctx, cacheKey(oldGen), legacyCacheKey)
	return nil
}

func (s *Service) load(ctx context.Context) (map[string]Item, error) {
	// 1. 当前代际缓存
	gen, err := s.currentGen(ctx)
	if err != nil {
		// Redis 异常时直接读库，避免阻断鉴权/限流等路径
		logx.WithContext(ctx).Errorf("appcfg gen read: %v", err)
		return s.loadFromDB(ctx)
	}
	key := cacheKey(gen)
	val, err := s.rdb.GetCtx(ctx, key)
	if err == nil && val != "" {
		var list []Item
		if json.Unmarshal([]byte(val), &list) == nil {
			return indexItems(list), nil
		}
	}

	// 2. miss：同代际请求 singleflight 回源，避免配置更新后的缓存击穿。
	value, err := s.flight.Do(strconv.FormatInt(gen, 10), func() (any, error) {
		list, loadErr := s.loader.ListEnabled(ctx)
		if loadErr != nil {
			return nil, loadErr
		}
		if payload, mErr := json.Marshal(list); mErr == nil {
			if cur, cErr := s.currentGen(ctx); cErr == nil && cur == gen {
				_ = s.rdb.SetexCtx(ctx, key, string(payload), int(s.cacheTTL.Seconds()))
			}
		}
		return indexItems(list), nil
	})
	if err != nil {
		return nil, err
	}
	items, ok := value.(map[string]Item)
	if !ok {
		return nil, fmt.Errorf("unexpected appcfg cache value")
	}
	return items, nil
}

func (s *Service) loadFromDB(ctx context.Context) (map[string]Item, error) {
	list, err := s.loader.ListEnabled(ctx)
	if err != nil {
		return nil, err
	}
	return indexItems(list), nil
}

func (s *Service) currentGen(ctx context.Context) (int64, error) {
	// go-zero Redis：键不存在时通常 err=nil 且 val=""；真实故障才非 nil。
	val, err := s.rdb.GetCtx(ctx, genKey)
	if err != nil {
		return 0, err
	}
	if val == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func cacheKey(gen int64) string {
	return fmt.Sprintf("%s%d", cacheKeyPrefix, gen)
}

func indexItems(list []Item) map[string]Item {
	m := make(map[string]Item, len(list))
	for _, it := range list {
		m[it.ConfigKey] = it
	}
	return m
}
