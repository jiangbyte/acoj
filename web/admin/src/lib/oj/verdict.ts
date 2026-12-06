/** OJ 评测结果展示字典（颜色与文案）。 */
export type VerdictKey =
  | 'AC'
  | 'WA'
  | 'TLE'
  | 'MLE'
  | 'RE'
  | 'CE'
  | 'SE'
  | 'Pending'
  | 'Judging'
  | string

const VERDICT_META: Record<string, { label: string; color: string }> = {
  AC: { label: 'Accepted', color: 'success' },
  WA: { label: 'Wrong Answer', color: 'error' },
  TLE: { label: 'Time Limit Exceeded', color: 'orange' },
  MLE: { label: 'Memory Limit Exceeded', color: 'orange' },
  RE: { label: 'Runtime Error', color: 'volcano' },
  CE: { label: 'Compile Error', color: 'purple' },
  SE: { label: 'System Error', color: 'default' },
  Pending: { label: 'Pending', color: 'processing' },
  Judging: { label: 'Judging', color: 'processing' },
  Queued: { label: 'Queued', color: 'processing' },
}

export function verdictLabel(v: VerdictKey): string {
  const key = String(v || '')
  return VERDICT_META[key]?.label || key || '-'
}

export function verdictColor(v: VerdictKey): string {
  const key = String(v || '')
  return VERDICT_META[key]?.color || 'default'
}

export function normalizeVerdict(status: string, verdict: string): string {
  if (verdict) return verdict
  if (status === 'pending' || status === 'queued') return 'Pending'
  if (status === 'judging' || status === 'running') return 'Judging'
  return status || 'Pending'
}
