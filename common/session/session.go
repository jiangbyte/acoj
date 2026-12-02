package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	RealmAdmin = "admin"
	RealmBiz   = "biz"

	// Redis key 按端前缀对称：admin:auth: / portal:auth:
	AdminKeyPrefix  = "admin:auth:"
	PortalKeyPrefix = "portal:auth:"

	// touchMinInterval 滑动续期最小写间隔，降低 Redis 写放大
	touchMinInterval = int64(60)
)

// Info 存入 Redis 的会话内容。
type Info struct {
	UserId             string `json:"user_id"`
	Username           string `json:"username"`
	Nickname           string `json:"nickname,omitempty"`
	OrgId              string `json:"org_id,omitempty"`
	Realm              string `json:"realm,omitempty"`
	Ip                 string `json:"ip,omitempty"`
	UserAgent          string `json:"user_agent,omitempty"`
	LoginAt            int64  `json:"login_at"`
	LastActiveAt       int64  `json:"last_active_at"`
	ExpireAt           int64  `json:"expire_at"` // 绝对截止（登录时 LoginAt+token_ttl）
	MustChangePassword bool   `json:"must_change_password"`
}

// OnlineUser 在线用户聚合（按 user_id）。
type OnlineUser struct {
	UserId     string
	Username   string
	Nickname   string
	Ip         string
	UserAgent  string
	LoginAt    int64 // 该用户最近一次登录
	TokenCount int
}

// TokenItem 单条令牌明细。
type TokenItem struct {
	Token  string // 仅 Store 内部使用，勿序列化给客户端
	ID     string // SHA-256(hex) 踢人句柄，可安全下发
	Info   Info
	Masked string // 展示用脱敏 token
}

// TTLProvider 按请求取当前会话绝对 TTL，支持改配热生效。
type TTLProvider func(ctx context.Context) time.Duration

// IntProvider 按请求取整型策略（空闲秒 / 并发上限）。
type IntProvider func(ctx context.Context) int

// Store 基于 Redis 的不透明 token 会话存储。
type Store struct {
	rdb           *redis.Redis
	ttlFn         TTLProvider
	idleFn        IntProvider
	maxConcurrent IntProvider
	keyPrefix     string
	realm         string
}

// NewStore 创建会话存储；keyPrefix 空则用 admin:auth:；realm 写入新建会话。
func NewStore(rdb *redis.Redis, ttlFn TTLProvider, keyPrefix, realm string) *Store {
	if ttlFn == nil {
		ttlFn = func(context.Context) time.Duration { return 24 * time.Hour }
	}
	if keyPrefix == "" {
		keyPrefix = AdminKeyPrefix
	}
	if realm == "" {
		realm = RealmAdmin
	}
	return &Store{rdb: rdb, ttlFn: ttlFn, keyPrefix: keyPrefix, realm: realm}
}

// SetIdleTimeout 设置空闲超时秒数提供者；0 表示关闭空闲检测。
func (s *Store) SetIdleTimeout(fn IntProvider) { s.idleFn = fn }

// SetMaxConcurrent 设置单账号并发会话上限提供者；0 表示不限制。
func (s *Store) SetMaxConcurrent(fn IntProvider) { s.maxConcurrent = fn }

func (s *Store) tokenKey(token string) string { return s.keyPrefix + "token:" + token }
func (s *Store) userTokensKey(userId string) string {
	return s.keyPrefix + "user:tokens:" + userId
}
func (s *Store) issuedTotalKey() string { return s.keyPrefix + "issued:total" }
func (s *Store) issuedZSetKey() string  { return s.keyPrefix + "issued:zset" }

func (s *Store) idleSeconds(ctx context.Context) int {
	if s.idleFn == nil {
		return 0
	}
	n := s.idleFn(ctx)
	if n < 0 {
		return 0
	}
	return n
}

func (s *Store) maxConcurrentSessions(ctx context.Context) int {
	if s.maxConcurrent == nil {
		return 0
	}
	n := s.maxConcurrent(ctx)
	if n < 0 {
		return 0
	}
	return n
}

// Create 生成 token 并写入 Redis；超并发上限时踢最旧会话。
func (s *Store) Create(ctx context.Context, info Info) (string, error) {
	// 1. 生成高熵不透明 token，写入绝对截止与最近活跃时间
	token, err := newToken()
	if err != nil {
		return "", err
	}
	if info.Realm == "" {
		info.Realm = s.realm
	}
	now := time.Now()
	ttl := s.ttlFn(ctx)
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	info.LoginAt = now.Unix()
	info.LastActiveAt = info.LoginAt
	info.ExpireAt = now.Add(ttl).Unix()
	payload, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	// 2. Redis TTL = min(绝对剩余, 空闲窗口)；无空闲则用绝对 TTL
	seconds := redisTTLSeconds(info.ExpireAt, now.Unix(), s.idleSeconds(ctx))
	if seconds <= 0 {
		seconds = 1
	}
	if err := s.rdb.SetexCtx(ctx, s.tokenKey(token), string(payload), seconds); err != nil {
		return "", err
	}
	_, err = s.rdb.SaddCtx(ctx, s.userTokensKey(info.UserId), token)
	if err != nil {
		_, _ = s.rdb.DelCtx(ctx, s.tokenKey(token))
		return "", err
	}
	_ = s.rdb.ExpireCtx(ctx, s.userTokensKey(info.UserId), int(info.ExpireAt-now.Unix()))
	// 3. 累计签发 + 按时间记入 zset（供 1h 新增统计）
	_, _ = s.rdb.IncrCtx(ctx, s.issuedTotalKey())
	_, _ = s.rdb.ZaddCtx(ctx, s.issuedZSetKey(), info.LoginAt, token)
	// 4. 超并发上限则按 LoginAt 踢最旧
	_ = s.enforceMaxConcurrent(ctx, info.UserId, token)
	return token, nil
}

// Peek 只读会话，不续期、不更新 LastActiveAt；超时则删除并返回 nil。
func (s *Store) Peek(ctx context.Context, token string) (*Info, error) {
	return s.load(ctx, token, false)
}

// Get 读取会话并在空闲窗口内滑动续期；超时/过期则删除并返回 nil。
func (s *Store) Get(ctx context.Context, token string) (*Info, error) {
	return s.load(ctx, token, true)
}

func (s *Store) load(ctx context.Context, token string, touch bool) (*Info, error) {
	val, err := s.rdb.GetCtx(ctx, s.tokenKey(token))
	if err != nil {
		return nil, err
	}
	if val == "" {
		return nil, nil
	}
	var info Info
	if err := json.Unmarshal([]byte(val), &info); err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	// 1. 绝对过期
	if info.ExpireAt > 0 && now >= info.ExpireAt {
		_ = s.Delete(ctx, token, info.UserId)
		return nil, nil
	}
	// 兼容旧会话：无 ExpireAt 时用 Redis TTL 语义，不强制绝对截止
	last := info.LastActiveAt
	if last == 0 {
		last = info.LoginAt
	}
	idle := s.idleSeconds(ctx)
	// 2. 空闲超时
	if idle > 0 && last > 0 && now-last >= int64(idle) {
		_ = s.Delete(ctx, token, info.UserId)
		return nil, nil
	}
	if !touch {
		return &info, nil
	}
	// 3. 滑动续期（节流写）
	if now-last >= touchMinInterval || info.LastActiveAt == 0 {
		info.LastActiveAt = now
		payload, err := json.Marshal(info)
		if err != nil {
			return &info, nil
		}
		seconds := redisTTLSeconds(info.ExpireAt, now, idle)
		if seconds <= 0 {
			_ = s.Delete(ctx, token, info.UserId)
			return nil, nil
		}
		_ = s.rdb.SetexCtx(ctx, s.tokenKey(token), string(payload), seconds)
	}
	return &info, nil
}

func redisTTLSeconds(expireAt, now int64, idle int) int {
	remainAbs := int64(24 * 3600)
	if expireAt > 0 {
		remainAbs = expireAt - now
	}
	if remainAbs <= 0 {
		return 0
	}
	if idle > 0 && int64(idle) < remainAbs {
		return idle
	}
	if remainAbs > int64(^uint32(0)>>1) {
		return int(^uint32(0) >> 1)
	}
	return int(remainAbs)
}

// enforceMaxConcurrent 保留最新 max 个会话（含刚创建的 keepToken），踢掉更旧的。
func (s *Store) enforceMaxConcurrent(ctx context.Context, userId, keepToken string) error {
	max := s.maxConcurrentSessions(ctx)
	if max <= 0 || userId == "" {
		return nil
	}
	items, err := s.ListTokensByUser(ctx, userId)
	if err != nil || len(items) <= max {
		return err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Info.LoginAt == items[j].Info.LoginAt {
			return items[i].Token < items[j].Token
		}
		return items[i].Info.LoginAt < items[j].Info.LoginAt
	})
	// 从最旧开始删，直到数量 == max；优先保留 keepToken
	needDrop := len(items) - max
	for _, it := range items {
		if needDrop <= 0 {
			break
		}
		if it.Token == keepToken {
			continue
		}
		_ = s.Delete(ctx, it.Token, userId)
		needDrop--
	}
	// 若仍超限（极端：全部是 keep），再删最旧非 keep 已处理完；若 keep 也超则不删 keep
	return nil
}

// Delete 注销单个 token。
func (s *Store) Delete(ctx context.Context, token, userId string) error {
	if _, err := s.rdb.DelCtx(ctx, s.tokenKey(token)); err != nil {
		return err
	}
	_, _ = s.rdb.ZremCtx(ctx, s.issuedZSetKey(), token)
	if userId != "" {
		_, err := s.rdb.SremCtx(ctx, s.userTokensKey(userId), token)
		return err
	}
	return nil
}

// DeleteAllByUser 吊销该用户全部会话（改密/停用/锁定后调用）。
func (s *Store) DeleteAllByUser(ctx context.Context, userId string) error {
	if userId == "" {
		return nil
	}
	setKey := s.userTokensKey(userId)
	tokens, err := s.rdb.SmembersCtx(ctx, setKey)
	if err != nil {
		return err
	}
	for _, token := range tokens {
		_, _ = s.rdb.DelCtx(ctx, s.tokenKey(token))
		_, _ = s.rdb.ZremCtx(ctx, s.issuedZSetKey(), token)
	}
	_, err = s.rdb.DelCtx(ctx, setKey)
	return err
}

// ListTokensByUser 列出用户当前有效令牌（只读 Peek，不续期）。
func (s *Store) ListTokensByUser(ctx context.Context, userId string) ([]TokenItem, error) {
	if userId == "" {
		return nil, nil
	}
	tokens, err := s.rdb.SmembersCtx(ctx, s.userTokensKey(userId))
	if err != nil {
		return nil, err
	}
	out := make([]TokenItem, 0, len(tokens))
	for _, token := range tokens {
		info, err := s.Peek(ctx, token)
		if err != nil || info == nil {
			_, _ = s.rdb.SremCtx(ctx, s.userTokensKey(userId), token)
			continue
		}
		out = append(out, TokenItem{
			Token:  token,
			ID:     TokenID(token),
			Info:   *info,
			Masked: maskToken(token),
		})
	}
	return out, nil
}

// DeleteByUserAndID 按用户与令牌句柄（SHA-256 hex）吊销单条会话。
func (s *Store) DeleteByUserAndID(ctx context.Context, userId, id string) error {
	id = strings.TrimSpace(id)
	if userId == "" || id == "" {
		return fmt.Errorf("user_id and token id required")
	}
	items, err := s.ListTokensByUser(ctx, userId)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.ID == id {
			return s.Delete(ctx, it.Token, userId)
		}
	}
	return fmt.Errorf("token not found")
}

// ScanOnlineUsers 扫描本 Store 命名空间下在线用户（按 user 聚合）。
func (s *Store) ScanOnlineUsers(ctx context.Context) ([]OnlineUser, error) {
	pattern := s.keyPrefix + "user:tokens:*"
	prefix := s.keyPrefix + "user:tokens:"
	var cursor uint64
	users := make([]OnlineUser, 0, 64)
	for {
		keys, next, err := s.rdb.ScanCtx(ctx, cursor, pattern, 100)
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			userId := strings.TrimPrefix(key, prefix)
			if userId == "" || userId == key {
				continue
			}
			tokens, err := s.ListTokensByUser(ctx, userId)
			if err != nil || len(tokens) == 0 {
				continue
			}
			u := OnlineUser{
				UserId:     userId,
				Username:   tokens[0].Info.Username,
				Nickname:   tokens[0].Info.Nickname,
				Ip:         tokens[0].Info.Ip,
				UserAgent:  tokens[0].Info.UserAgent,
				LoginAt:    tokens[0].Info.LoginAt,
				TokenCount: len(tokens),
			}
			for i := 1; i < len(tokens); i++ {
				if tokens[i].Info.LoginAt > u.LoginAt {
					u.LoginAt = tokens[i].Info.LoginAt
					u.Ip = tokens[i].Info.Ip
					u.UserAgent = tokens[i].Info.UserAgent
					u.Username = tokens[i].Info.Username
					u.Nickname = tokens[i].Info.Nickname
				}
			}
			users = append(users, u)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return users, nil
}

// CountOnlineTokens 当前有效 token 数（扫描 user-tokens 集合基数之和，并清理空壳）。
func (s *Store) CountOnlineTokens(ctx context.Context) (int64, error) {
	users, err := s.ScanOnlineUsers(ctx)
	if err != nil {
		return 0, err
	}
	var n int64
	for _, u := range users {
		n += int64(u.TokenCount)
	}
	return n, nil
}

// IssuedTotal 累计签发令牌数。
func (s *Store) IssuedTotal(ctx context.Context) (int64, error) {
	val, err := s.rdb.GetCtx(ctx, s.issuedTotalKey())
	if err != nil {
		return 0, err
	}
	if val == "" {
		return 0, nil
	}
	var n int64
	_, _ = fmt.Sscan(val, &n)
	return n, nil
}

// IssuedSince 自 unix 秒起累计签发数（zset 计数）。
func (s *Store) IssuedSince(ctx context.Context, sinceUnix int64) (int64, error) {
	n, err := s.rdb.ZcountCtx(ctx, s.issuedZSetKey(), sinceUnix, time.Now().Unix()+1)
	return int64(n), err
}

// Realm 返回本 Store 绑定的端标识。
func (s *Store) Realm() string { return s.realm }

// TokenID 对原始 token 做 SHA-256 hex，用作对外踢人句柄。
func TokenID(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func maskToken(token string) string {
	if len(token) <= 12 {
		return token
	}
	return token[:6] + "..." + token[len(token)-4:]
}

func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
