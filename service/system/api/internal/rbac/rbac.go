package rbac

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	userPermsKey = "rbac:user:perms:"
	userResKey   = "rbac:user:resources:"
	userGenKey   = "rbac:user:gen:"
	cacheTTL     = 30 * 60 // seconds
)

// PermLoader 从持久层加载用户权限码。
type PermLoader func(ctx context.Context, userId string) ([]string, error)

// Guard 权限校验与缓存。
type Guard struct {
	rdb         *redis.Redis
	loader      PermLoader
	scopeLoader ScopeLoader
}

func NewGuard(rdb *redis.Redis, loader PermLoader) *Guard {
	return &Guard{rdb: rdb, loader: loader}
}

// Require 要求当前用户具备指定权限码。
func (g *Guard) Require(ctx context.Context, userId, code string) error {
	codes, err := g.ListPerms(ctx, userId)
	if err != nil {
		return err
	}
	for _, c := range codes {
		if c == code {
			return nil
		}
	}
	return errorx.New(403, "无权限")
}

// ListPerms 获取用户权限码（带 Redis 缓存）。
func (g *Guard) ListPerms(ctx context.Context, userId string) ([]string, error) {
	var codes []string
	for attempt := 0; attempt < 2; attempt++ {
		gen := g.userGeneration(ctx, userId)
		key := userPermsKey + userId + ":" + strconv.FormatInt(gen, 10)
		val, err := g.rdb.GetCtx(ctx, key)
		if err == nil && val != "" {
			var cached []string
			if json.Unmarshal([]byte(val), &cached) == nil {
				return cached, nil
			}
		}
		codes, err = g.loader(ctx, userId)
		if err != nil {
			return nil, err
		}
		if cur := g.userGeneration(ctx, userId); cur != gen {
			continue
		}
		if codes == nil {
			codes = []string{}
		}
		raw, _ := json.Marshal(codes)
		if err := g.rdb.SetexCtx(ctx, key, string(raw), cacheTTL); err != nil {
			return nil, err
		}
		return codes, nil
	}
	if codes == nil {
		codes = []string{}
	}
	return codes, nil
}

func (g *Guard) userGeneration(ctx context.Context, userId string) int64 {
	val, err := g.rdb.GetCtx(ctx, userGenKey+userId)
	if err != nil || val == "" {
		return 0
	}
	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (g *Guard) Generation(ctx context.Context, userId string) int64 {
	return g.userGeneration(ctx, userId)
}

// InvalidateUser 推进用户 RBAC 代际；旧代际回填不会再被新请求读取。
func (g *Guard) InvalidateUser(ctx context.Context, userId string) error {
	if userId == "" {
		return nil
	}
	if _, err := g.rdb.IncrCtx(ctx, userGenKey+userId); err != nil {
		return fmt.Errorf("invalidate rbac generation: %w", err)
	}
	_, _ = g.rdb.DelCtx(ctx, userPermsKey+userId)
	_, _ = g.rdb.DelCtx(ctx, userResKey+userId)
	_, _ = g.rdb.DelCtx(ctx, userScopeKey+userId)
	return nil
}

// InvalidateUsers 批量清理。
func (g *Guard) InvalidateUsers(ctx context.Context, userIds []string) error {
	for _, id := range userIds {
		if id == "" {
			continue
		}
		if err := g.InvalidateUser(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// CacheResources 缓存用户资源 JSON。
func (g *Guard) CacheResourcesAt(ctx context.Context, userId string, generation int64, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := g.rdb.SetexCtx(ctx, userResKey+userId+":"+strconv.FormatInt(generation, 10), string(raw), cacheTTL); err != nil {
		return err
	}
	return nil
}

// GetCachedResources 读取资源缓存。
func (g *Guard) GetCachedResources(ctx context.Context, userId string, dest any) (bool, error) {
	return g.GetCachedResourcesAt(ctx, userId, g.userGeneration(ctx, userId), dest)
}

func (g *Guard) GetCachedResourcesAt(ctx context.Context, userId string, generation int64, dest any) (bool, error) {
	gen := generation
	val, err := g.rdb.GetCtx(ctx, userResKey+userId+":"+strconv.FormatInt(gen, 10))
	if err != nil {
		return false, err
	}
	if val == "" {
		return false, nil
	}
	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return false, fmt.Errorf("decode resource cache: %w", err)
	}
	return true, nil
}
