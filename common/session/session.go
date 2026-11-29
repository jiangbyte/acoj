package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	MustChangePassword bool   `json:"must_change_password"`
}

// OnlineUser 在线用户聚合（按 user_id）。
type OnlineUser struct {
	UserId    string
	Username  string
	Nickname  string
	Ip        string
	UserAgent string
	LoginAt   int64 // 该用户最近一次登录
	TokenCount int
}

// TokenItem 单条令牌明细。
type TokenItem struct {
	Token     string
	Info      Info
	Masked    string // 展示用脱敏 token
}

// TTLProvider 按请求取当前会话 TTL，支持改配热生效。
type TTLProvider func(ctx context.Context) time.Duration

// Store 基于 Redis 的不透明 token 会话存储。
type Store struct {
	rdb       *redis.Redis
	ttlFn     TTLProvider
	keyPrefix string
	realm     string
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

func (s *Store) tokenKey(token string) string { return s.keyPrefix + "token:" + token }
func (s *Store) userTokensKey(userId string) string {
	return s.keyPrefix + "user:tokens:" + userId
}
func (s *Store) issuedTotalKey() string { return s.keyPrefix + "issued:total" }
func (s *Store) issuedZSetKey() string  { return s.keyPrefix + "issued:zset" }

// Create 生成 token 并写入 Redis。
func (s *Store) Create(ctx context.Context, info Info) (string, error) {
	// 1. 生成高熵不透明 token
	token, err := newToken()
	if err != nil {
		return "", err
	}
	if info.Realm == "" {
		info.Realm = s.realm
	}
	info.LoginAt = time.Now().Unix()
	payload, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	// 2. 取当前 TTL，写入会话键并登记用户 token 集合
	ttl := s.ttlFn(ctx)
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	seconds := int(ttl.Seconds())
	if err := s.rdb.SetexCtx(ctx, s.tokenKey(token), string(payload), seconds); err != nil {
		return "", err
	}
	_, err = s.rdb.SaddCtx(ctx, s.userTokensKey(info.UserId), token)
	if err != nil {
		_, _ = s.rdb.DelCtx(ctx, s.tokenKey(token))
		return "", err
	}
	_ = s.rdb.ExpireCtx(ctx, s.userTokensKey(info.UserId), seconds)
	// 3. 累计签发 + 按时间记入 zset（供 1h 新增统计）
	_, _ = s.rdb.IncrCtx(ctx, s.issuedTotalKey())
	_, _ = s.rdb.ZaddCtx(ctx, s.issuedZSetKey(), info.LoginAt, token)
	return token, nil
}

// Get 按 token 读取会话。
func (s *Store) Get(ctx context.Context, token string) (*Info, error) {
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
	return &info, nil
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

// DeleteAllByUser 吊销该用户全部会话（改密/停用后调用）。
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

// ListTokensByUser 列出用户当前有效令牌。
func (s *Store) ListTokensByUser(ctx context.Context, userId string) ([]TokenItem, error) {
	if userId == "" {
		return nil, nil
	}
	tokens, err := s.rdb.SmembersCtx(ctx, s.userTokensKey(userId))
	if err != nil {
		return nil, err
	}
	out := make([]TokenItem, 0, len(tokens))
	alive := make([]string, 0, len(tokens))
	for _, token := range tokens {
		info, err := s.Get(ctx, token)
		if err != nil || info == nil {
			_, _ = s.rdb.SremCtx(ctx, s.userTokensKey(userId), token)
			continue
		}
		alive = append(alive, token)
		out = append(out, TokenItem{Token: token, Info: *info, Masked: maskToken(token)})
	}
	_ = alive
	return out, nil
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
