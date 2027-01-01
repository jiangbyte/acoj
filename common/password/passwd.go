package password

import (
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/jiangbyte/acoj/common/errorx"
	"golang.org/x/crypto/bcrypt"
)

var (
	specialRe  = regexp.MustCompile(`[^a-zA-Z0-9]`)
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)
)

// 高频弱口令（小写比对）；命中即拒绝。
var weakPasswords = map[string]struct{}{
	"123456": {}, "12345678": {}, "123456789": {}, "password": {}, "password1": {},
	"admin123": {}, "admin@123": {}, "qwerty": {}, "abc123": {}, "111111": {},
	"000000": {}, "666666": {}, "888888": {}, "1qaz2wsx": {}, "admin": {},
	"passw0rd": {}, "p@ssw0rd": {}, "letmein": {}, "welcome": {}, "iloveyou": {},
}

// Policy 密码策略参数。
type Policy struct {
	MinLen       int
	HistoryCount int
	ExpireDays   int
}

// ValidateUsername 用户名仅字母数字下划线，长度 3～32。
func ValidateUsername(username string) error {
	if !usernameRe.MatchString(username) {
		return errorx.New(400, "用户名仅支持字母、数字和下划线，长度 3～32")
	}
	return nil
}

// containsHan 是否包含汉字。
func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// ValidateComplexity 校验密码：禁中文、弱口令、最小长度；complexityEnabled 时再要求大小写+数字+特殊字符。
func ValidateComplexity(password string, minLen int, complexityEnabled bool) error {
	// 1. 禁止中文
	if containsHan(password) {
		return errorx.New(400, "密码不能包含中文")
	}
	// 2. 弱口令字典
	if IsWeak(password) {
		return errorx.New(400, "密码过于简单，请更换")
	}
	// 3. 最小长度
	if minLen <= 0 {
		minLen = 8
	}
	if len(password) < minLen {
		return errorx.New(400, "密码长度不足")
	}
	if !complexityEnabled {
		return nil
	}
	// 4. 复杂度：大小写 + 数字 + 特殊字符
	var upper, lower, digit, special bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		case specialRe.MatchString(string(r)):
			special = true
		}
	}
	if !upper || !lower || !digit || !special {
		return errorx.New(400, "密码须包含大小写字母、数字和特殊字符")
	}
	return nil
}

// IsWeak 是否命中内置弱口令字典（忽略大小写）。
func IsWeak(password string) bool {
	_, ok := weakPasswords[strings.ToLower(strings.TrimSpace(password))]
	return ok
}

// Hash 生成 bcrypt 哈希。
func Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Match 比对明文与哈希。
func Match(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// HistoryCount 规范化历史复用条数：负数回落默认 5，0 表示不限制。
func HistoryCount(n int) int {
	if n < 0 {
		return 5
	}
	return n
}

// InHistory 新密码是否命中历史哈希。
func InHistory(password string, historyHashes []string) bool {
	for _, h := range historyHashes {
		if Match(h, password) {
			return true
		}
	}
	return false
}

// Expired 按过期天数判断密码是否过期；expireDays≤0 表示不启用过期。
func Expired(changedAt time.Time, expireDays int, now time.Time) bool {
	if expireDays <= 0 {
		return false
	}
	if changedAt.IsZero() {
		return true
	}
	return now.After(changedAt.AddDate(0, 0, expireDays))
}
