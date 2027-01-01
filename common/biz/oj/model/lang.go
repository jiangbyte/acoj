package model

import "strings"

/**
 * 规范化语言列表：去空白、小写、去重，仅保留支持集；非法项丢弃。
 */
func NormalizeLanguages(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" {
			continue
		}
		if !isSupportedLang(s) {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

/** 将逗号串解析为语言列表（空串表示未限制）。 */
func ParseLanguages(csv string) []string {
	csv = strings.TrimSpace(csv)
	if csv == "" {
		return nil
	}
	parts := strings.Split(csv, ",")
	return NormalizeLanguages(parts)
}

/** 语言列表编码为逗号串；空切片表示未限制（落库空串）。 */
func JoinLanguages(langs []string) string {
	norm := NormalizeLanguages(langs)
	if len(norm) == 0 {
		return ""
	}
	return strings.Join(norm, ",")
}

/**
 * 题目是否允许该语言。
 * allowedCSV 为空表示全部 SupportedLanguages 可用。
 */
func LanguageAllowed(allowedCSV, lang string) bool {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if !isSupportedLang(lang) {
		return false
	}
	allowed := ParseLanguages(allowedCSV)
	if len(allowed) == 0 {
		return true
	}
	for _, a := range allowed {
		if a == lang {
			return true
		}
	}
	return false
}

/** 对外展示用语言列表：空限制时返回全量支持集副本。 */
func EffectiveLanguages(allowedCSV string) []string {
	allowed := ParseLanguages(allowedCSV)
	if len(allowed) == 0 {
		out := make([]string, len(SupportedLanguages))
		copy(out, SupportedLanguages)
		return out
	}
	return allowed
}

func isSupportedLang(s string) bool {
	for _, v := range SupportedLanguages {
		if v == s {
			return true
		}
	}
	return false
}
