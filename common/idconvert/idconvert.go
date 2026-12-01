package idconvert

import (
	"strconv"
	"strings"
)

// ParseID 将字符串解析为 uint64 ID；空串返回 0 不报错。
func ParseID(s string) (uint64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	return strconv.ParseUint(s, 10, 64)
}

// FormatID 将 uint64 ID 格式化为字符串。
func FormatID(id uint64) string {
	return strconv.FormatUint(id, 10)
}

// ParseIDs 将字符串切片解析为 uint64 切片；跳过空字符串，显式 "0" 保留为 0。
// 入参为 nil 时返回 nil（保留「无范围过滤」语义，避免被当成空 IN / 1=0）。
func ParseIDs(ss []string) ([]uint64, error) {
	if ss == nil {
		return nil, nil
	}
	out := make([]uint64, 0, len(ss))
	for _, s := range ss {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// FormatIDs 将 uint64 切片格式化为字符串切片。
func FormatIDs(ids []uint64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatUint(id, 10)
	}
	return out
}
