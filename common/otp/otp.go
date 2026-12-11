package otp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// 场景：登录与找回密码命名空间隔离。
const (
	SceneLogin         = "login"
	SceneResetPassword = "reset_password"
	SceneBindEmail     = "bind_email"
)

// MaxBindVerifyAttempts 绑定邮箱 OTP 单目标最大尝试次数（防暴力猜码）。
const MaxBindVerifyAttempts = 5

// IntProvider 动态取整型配置。
type IntProvider func(ctx context.Context) int

// Store 基于 Redis 的一次性 OTP。
type Store struct {
	rdb        *redis.Redis
	keyPrefix  string
	ttlFn      IntProvider
	lengthFn   IntProvider
	intervalFn IntProvider
}

// NewStore 创建 OTP 存储；keyPrefix 由调用方按端指定（如 admin:otp: / portal:otp:）。
func NewStore(rdb *redis.Redis, keyPrefix string, ttlFn, lengthFn, intervalFn IntProvider) *Store {
	if ttlFn == nil {
		ttlFn = func(context.Context) int { return 300 }
	}
	if lengthFn == nil {
		lengthFn = func(context.Context) int { return 6 }
	}
	if intervalFn == nil {
		intervalFn = func(context.Context) int { return 60 }
	}
	return &Store{rdb: rdb, keyPrefix: keyPrefix, ttlFn: ttlFn, lengthFn: lengthFn, intervalFn: intervalFn}
}

func (s *Store) codeKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":code:" + strings.ToLower(strings.TrimSpace(target))
}

func (s *Store) intervalKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":interval:" + strings.ToLower(strings.TrimSpace(target))
}

// Issue 生成并写入 OTP；若在发送间隔内返回 ok=false。
func (s *Store) Issue(ctx context.Context, scene, channel, target string) (code string, ttlSec int, ok bool, err error) {
	target = strings.TrimSpace(target)
	if scene == "" || channel == "" || target == "" {
		return "", 0, false, fmt.Errorf("invalid otp target")
	}
	interval := s.intervalFn(ctx)
	if interval < 0 {
		interval = 0
	}
	length := s.lengthFn(ctx)
	if length < 4 {
		length = 6
	}
	if length > 8 {
		length = 8
	}
	code, err = randomDigits(length)
	if err != nil {
		return "", 0, false, err
	}
	ttlSec = s.ttlFn(ctx)
	if ttlSec <= 0 {
		ttlSec = 300
	}
	ck := s.codeKey(scene, channel, target)
	ik := s.intervalKey(scene, channel, target)
	flag, err := s.rdb.EvalCtx(ctx, `
if ARGV[1] == '1' and redis.call('EXISTS', KEYS[2]) == 1 then
  return 0
end
redis.call('SETEX', KEYS[1], ARGV[2], ARGV[3])
if ARGV[1] == '1' then
  redis.call('SETEX', KEYS[2], ARGV[4], ARGV[3])
end
return 1
`, []string{ck, ik}, boolString(interval > 0), ttlSec, code, interval)
	if err != nil {
		return "", 0, false, err
	}
	if !redisFlag(flag) {
		return "", 0, false, nil
	}
	return code, ttlSec, true, nil
}

// ReleaseIssue 仅供发送失败回滚；只有仍由本次 code 持有时才删除。
func (s *Store) ReleaseIssue(ctx context.Context, scene, channel, target, code string) {
	_, _ = s.rdb.EvalCtx(ctx, `
if redis.call('GET', KEYS[2]) == ARGV[1] then
  redis.call('DEL', KEYS[2])
end
if redis.call('GET', KEYS[1]) == ARGV[1] then
  redis.call('DEL', KEYS[1])
end
return 1
`, []string{s.codeKey(scene, channel, target), s.intervalKey(scene, channel, target)}, code)
}

// luaCompareDel 匹配成功才删除；返回 1 成功、-1 不匹配、0 不存在。
const luaCompareDel = `
local v = redis.call('GET', KEYS[1])
if not v then return 0 end
if string.lower(v) ~= string.lower(ARGV[1]) then return -1 end
redis.call('DEL', KEYS[1])
return 1
`

// Verify 校验并删除；大小写不敏感；错码不烧有效码。
func (s *Store) Verify(ctx context.Context, scene, channel, target, code string) bool {
	target = strings.TrimSpace(target)
	code = strings.TrimSpace(code)
	if scene == "" || channel == "" || target == "" || code == "" {
		return false
	}
	ck := s.codeKey(scene, channel, target)
	res, err := s.rdb.EvalCtx(ctx, luaCompareDel, []string{ck}, code)
	if err != nil {
		return false
	}
	n, ok := res.(int64)
	return ok && n == 1
}

func (s *Store) attemptKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":attempts:" + strings.ToLower(strings.TrimSpace(target))
}

// VerifyCapped 与 Verify 相同，但失败累计次数，达到 maxAttempts 后拒绝（防暴力猜码）；成功清零。
func (s *Store) VerifyCapped(ctx context.Context, scene, channel, target, code string, maxAttempts int) bool {
	target = strings.TrimSpace(target)
	code = strings.TrimSpace(code)
	if scene == "" || channel == "" || target == "" || code == "" {
		return false
	}
	ak := s.attemptKey(scene, channel, target)
	if maxAttempts > 0 {
		if n, err := s.rdb.GetCtx(ctx, ak); err == nil && n != "" {
			if cnt, _ := strconv.Atoi(n); cnt >= maxAttempts {
				return false
			}
		}
	}
	if s.Verify(ctx, scene, channel, target, code) {
		_, _ = s.rdb.DelCtx(ctx, ak)
		return true
	}
	ttl := s.ttlFn(ctx)
	if ttl <= 0 {
		ttl = 300
	}
	_, _ = s.rdb.EvalCtx(ctx, `local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('EXPIRE', KEYS[1], ARGV[1]) end
return n`, []string{ak}, ttl)
	return false
}

func (s *Store) tokenKey(scene, channel, token string) string {
	return s.keyPrefix + scene + ":" + channel + ":token:" + strings.TrimSpace(token)
}

func (s *Store) tokenByTargetKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":token_by_target:" + strings.ToLower(strings.TrimSpace(target))
}

// IssueToken 签发一次性重置令牌（长随机串，不暴露邮箱）；间隔内返回 ok=false。
func (s *Store) IssueToken(ctx context.Context, scene, channel, target string) (token string, ttlSec int, ok bool, err error) {
	target = strings.TrimSpace(target)
	if scene == "" || channel == "" || target == "" {
		return "", 0, false, fmt.Errorf("invalid reset token target")
	}
	interval := s.intervalFn(ctx)
	if interval < 0 {
		interval = 0
	}
	// 1. 生成 32 字节随机令牌
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", 0, false, err
	}
	token = hex.EncodeToString(buf)
	ttlSec = s.ttlFn(ctx)
	if ttlSec <= 0 {
		ttlSec = 300
	}

	// 2. 原子作废旧链接、写双向指针并占用发送间隔
	byTarget := s.tokenByTargetKey(scene, channel, target)
	ik := s.intervalKey(scene, channel, target)
	flag, err := s.rdb.EvalCtx(ctx, `
if ARGV[1] == '1' and redis.call('EXISTS', KEYS[3]) == 1 then
  return 0
end
local old = redis.call('GET', KEYS[2])
if old then
  redis.call('DEL', ARGV[2] .. old)
end
redis.call('SETEX', KEYS[1], ARGV[3], ARGV[4])
redis.call('SETEX', KEYS[2], ARGV[3], ARGV[5])
if ARGV[1] == '1' then
  redis.call('SETEX', KEYS[3], ARGV[6], ARGV[5])
end
return 1
`, []string{s.tokenKey(scene, channel, token), byTarget, ik},
		boolString(interval > 0), s.keyPrefix+scene+":"+channel+":token:", ttlSec, target, token, interval)
	if err != nil {
		return "", 0, false, err
	}
	if !redisFlag(flag) {
		return "", 0, false, nil
	}
	return token, ttlSec, true, nil
}

// ReleaseToken 仅供发送失败回滚；不会删除后来签发的新令牌。
func (s *Store) ReleaseToken(ctx context.Context, scene, channel, target, token string) {
	_, _ = s.rdb.EvalCtx(ctx, `
if redis.call('GET', KEYS[2]) == ARGV[1] then
  redis.call('DEL', KEYS[2])
end
if redis.call('GET', KEYS[1]) == ARGV[2] then
  redis.call('DEL', KEYS[1])
end
if redis.call('GET', KEYS[3]) == ARGV[1] then
  redis.call('DEL', KEYS[3])
end
return 1
`, []string{s.tokenKey(scene, channel, token), s.tokenByTargetKey(scene, channel, target), s.intervalKey(scene, channel, target)}, token, target)
}

// ConsumeToken 校验并消费令牌，返回绑定的目标（邮箱）；一次性。
func (s *Store) ConsumeToken(ctx context.Context, scene, channel, token string) (target string, ok bool) {
	token = strings.TrimSpace(token)
	if scene == "" || channel == "" || token == "" {
		return "", false
	}
	tk := s.tokenKey(scene, channel, token)
	target, err := s.rdb.GetCtx(ctx, tk)
	if err != nil || target == "" {
		return "", false
	}
	res, err := s.rdb.EvalCtx(ctx, `
local v = redis.call('GET', KEYS[1])
if not v then return false end
if redis.call('GET', KEYS[2]) == ARGV[1] then
  redis.call('DEL', KEYS[2])
end
redis.call('DEL', KEYS[1])
return v
`, []string{tk, s.tokenByTargetKey(scene, channel, target)}, token)
	if err != nil || res == nil || res == false {
		return "", false
	}
	consumed, ok := res.(string)
	return consumed, ok && consumed != ""
}

func boolString(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func redisFlag(v any) bool {
	switch n := v.(type) {
	case int64:
		return n == 1
	case int:
		return n == 1
	case string:
		return n == "1"
	default:
		return false
	}
}

func randomDigits(n int) (string, error) {
	var b strings.Builder
	b.Grow(n)
	ten := big.NewInt(10)
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, ten)
		if err != nil {
			return "", err
		}
		b.WriteByte(byte('0' + v.Int64()))
	}
	return b.String(), nil
}

// NormalizeEmail 规范化邮箱。
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeChannel 规范化 OTP 通道；空串默认 email。
func NormalizeChannel(ch string) string {
	ch = strings.ToLower(strings.TrimSpace(ch))
	if ch == "" {
		return "email"
	}
	return ch
}

// ValidEmail 简易邮箱格式校验。
func ValidEmail(email string) bool {
	email = NormalizeEmail(email)
	if email == "" || len(email) > 128 {
		return false
	}
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || at == len(email)-1 {
		return false
	}
	if strings.Contains(email[:at], " ") || !strings.Contains(email[at+1:], ".") {
		return false
	}
	return true
}
