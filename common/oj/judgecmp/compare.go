package judgecmp

import "strings"

// Normalize 规范化文本：统一换行、去掉每行行尾空白、去掉全文末尾多余空行。
func Normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// Equal 规范化后比较。
func Equal(got, want string) bool {
	return Normalize(got) == Normalize(want)
}
