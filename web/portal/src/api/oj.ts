import { http } from '@/lib/http'

export function pageProblem(params: any) {
  return http.get('/api/portal/v1/oj/problem/page', { params }) as Promise<any>
}

export function getProblemDetail(id: string) {
  return http.get('/api/portal/v1/oj/problem/detail', { params: { id } }) as Promise<any>
}

export function listCategories() {
  return http.get('/api/portal/v1/oj/category/list') as Promise<any>
}

export function listTags() {
  return http.get('/api/portal/v1/oj/tag/list') as Promise<any>
}

export function createSubmission(data: {
  problem_id: string
  language: string
  source_code: string
  /** formal=正式测例；sample=仅样例 */
  submit_kind?: 'formal' | 'sample'
}) {
  return http.post('/api/portal/v1/oj/submission/create', data) as Promise<any>
}

export function pageSubmission(params: any) {
  return http.get('/api/portal/v1/oj/submission/page', { params }) as Promise<any>
}

export function getSubmissionDetail(id: string) {
  return http.get('/api/portal/v1/oj/submission/detail', { params: { id } }) as Promise<any>
}

/** 工作台：本题提交历史（精简字段，强制本人）。 */
export function pageWorkbenchHistory(params: {
  problem_id: string
  page: string
  page_size: string
}) {
  return http.get('/api/portal/v1/oj/workbench/submission/history', { params }) as Promise<any>
}

/** 工作台：评测结果摘要（无源码，测点仅聚合统计）。 */
export function getWorkbenchResult(id: string) {
  return http.get('/api/portal/v1/oj/workbench/submission/result', { params: { id } }) as Promise<any>
}
