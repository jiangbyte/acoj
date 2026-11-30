package idconvert

import (
	"strconv"
	"strings"
)

// ParseID 将字符串解析为 int64 ID；空串返回 0 不报错。
func ParseID(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	return strconv.ParseInt(s, 10, 64)
}

// FormatID 将 int64 ID 格式化为字符串。
func FormatID(id int64) string {
	return strconv.FormatInt(id, 10)
}

// ParseIDs 将字符串切片解析为 int64 切片；跳过空字符串，显式 "0" 保留为 0。
func ParseIDs(ss []string) ([]int64, error) {
	out := make([]int64, 0, len(ss))
	for _, s := range ss {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// FormatIDs 将 int64 切片格式化为字符串切片。
func FormatIDs(ids []int64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatInt(id, 10)
	}
	return out
}
