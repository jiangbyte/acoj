/**
 * OJ 支持语言：下拉选项、默认 starter、过滤工具。
 * 扩展新语言时只改本文件（并同步后端 SupportedLanguages）。
 */

export type LanguageOption = {
  label: string
  value: string
}

/** 语言下拉选项（顺序即展示顺序）。 */
export const LANGUAGE_OPTIONS: LanguageOption[] = [
  { label: 'C', value: 'c' },
  { label: 'C++', value: 'cpp' },
  { label: 'Go', value: 'go' },
]

/** 支持语言 value 列表，与 LANGUAGE_OPTIONS 同步。 */
export const SUPPORTED_LANGUAGES: string[] = LANGUAGE_OPTIONS.map((o) => o.value)

/** 默认选中语言。 */
export const DEFAULT_LANGUAGE = 'cpp'

/** 各语言 starter 骨架（不含题解）。 */
export const STARTER_TEMPLATES: Record<string, string> = {
  c: '#include <stdio.h>\n\nint main(void) {\n  \n  return 0;\n}\n',
  cpp: '#include <bits/stdc++.h>\nusing namespace std;\n\nint main() {\n  \n  return 0;\n}\n',
  go: 'package main\n\nimport "fmt"\n\nfunc main() {\n\t\n}\n',
}

/**
 * 按题目允许列表过滤语言选项；空/未限制时返回全量。
 */
export function filterLanguageOptions(allowed?: string[] | null): LanguageOption[] {
  if (!Array.isArray(allowed) || !allowed.length) {
    return LANGUAGE_OPTIONS
  }
  const set = new Set(allowed.map(String))
  const filtered = LANGUAGE_OPTIONS.filter((o) => set.has(o.value))
  return filtered.length ? filtered : LANGUAGE_OPTIONS
}

/** 取语言对应 starter；未知语言返回空串。 */
export function starterTemplate(lang: string): string {
  return STARTER_TEMPLATES[lang] || ''
}
