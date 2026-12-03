package convert

import (
	"strconv"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/errorx"
)

// Int64FromString 将入站字符串显式转为 int64。
func Int64FromString(s string) (int64, error) {
	// 1. 去掉首尾空白，空串直接判非法，避免 strconv 产生难读错误
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errorx.New(400, "数字不能为空")
	}
	// 2. 按十进制解析；失败返回可对外展示的业务错误
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, errorx.New(400, "数字格式不正确")
	}
	return v, nil
}

// Int64ToString 将出站 int64 显式转为十进制字符串。
func Int64ToString(v int64) string {
	return strconv.FormatInt(v, 10)
}

// IntFromString 将入站字符串显式转为 int。
func IntFromString(s string) (int, error) {
	// 1. 先走 int64 解析，统一空串与非法格式处理
	v, err := Int64FromString(s)
	if err != nil {
		return 0, err
	}
	// 2. 校验是否落在平台 int 范围内，防止静默截断
	if int64(int(v)) != v {
		return 0, errorx.New(400, "数字超出范围")
	}
	return int(v), nil
}

// IntToString 将出站 int 显式转为十进制字符串。
func IntToString(v int) string {
	return strconv.Itoa(v)
}

// ParseStatus 解析可选 status；空串用默认值。
func ParseStatus(s string, def int64) (int64, error) {
	if s == "" {
		return def, nil
	}
	v, err := Int64FromString(s)
	if err != nil {
		return 0, errorx.New(400, "状态无效")
	}
	return v, nil
}

// ParseSort 解析可选 sort；空串用默认值。
func ParseSort(s string, def int64) (int64, error) {
	if s == "" {
		return def, nil
	}
	v, err := Int64FromString(s)
	if err != nil {
		return 0, errorx.New(400, "排序值无效")
	}
	return v, nil
}

// ParseFlag 解析可选 0/1 标记；空串用默认值。
func ParseFlag(s string, def int64) (int64, error) {
	if s == "" {
		return def, nil
	}
	v, err := Int64FromString(s)
	if err != nil || (v != 0 && v != 1) {
		return 0, errorx.New(400, "标志值无效")
	}
	return v, nil
}

// TimeLayout 出站/入站统一时间布局。
const TimeLayout = "2006-01-02 15:04:05"

// DateTimeLayout 与 TimeLayout 相同，保留给已有调用。
const DateTimeLayout = TimeLayout

// TimeToString 出站时间统一为 TimeLayout；零值返回空串。
func TimeToString(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(TimeLayout)
}

// TimePtrToString 指针时间出站；nil 或零值返回空串。
func TimePtrToString(t *time.Time) string {
	if t == nil {
		return ""
	}
	return TimeToString(*t)
}

// Int64FromStringDef 空串用默认值；非空按 Int64FromString 解析。
func Int64FromStringDef(s string, def int64) (int64, error) {
	if strings.TrimSpace(s) == "" {
		return def, nil
	}
	return Int64FromString(s)
}

// ParseLocalDateTime 按 TimeLayout 解析本地时间；空串非法。
func ParseLocalDateTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, errorx.New(400, "时间不能为空")
	}
	t, err := time.ParseInLocation(TimeLayout, s, time.Local)
	if err != nil {
		return time.Time{}, errorx.New(400, "时间格式须为 "+TimeLayout)
	}
	return t, nil
}

// UnixToString 将 Unix 秒时间戳格式化为 TimeLayout；≤0 返回空串。
func UnixToString(unix int64) string {
	if unix <= 0 {
		return ""
	}
	return time.Unix(unix, 0).Format(TimeLayout)
}

// MaskTail 脱敏：空串保持空；短于等于 keep 位全掩；否则保留末 keep 位。
func MaskTail(raw string, keep int) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if keep < 0 {
		keep = 0
	}
	if len(raw) <= keep {
		return "****"
	}
	return "****" + raw[len(raw)-keep:]
}

// DerefString 解引用字符串指针；nil 返回空串。
func DerefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// StringPtr 空串返回 nil，便于写可空列。
func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Flag01 将布尔转为出站 "0"/"1"。
func Flag01(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
