import { http } from '@/lib/http'

export function createProblem(data: any) {
  return http.post('/api/system/v1/oj/problem/create', data) as Promise<any>
}

export function updateProblem(data: any) {
  return http.post('/api/system/v1/oj/problem/update', data) as Promise<any>
}

export function deleteProblem(ids: string[]) {
  return http.post('/api/system/v1/oj/problem/delete', { ids }) as Promise<any>
}

export function getProblemDetail(id: string) {
  return http.get('/api/system/v1/oj/problem/detail', { params: { id } }) as Promise<any>
}

export function pageProblem(params: any) {
  return http.get('/api/system/v1/oj/problem/page', { params }) as Promise<any>
}

/** multipart 导入 FPS/Hydro */
export function importProblem(file: File, format = 'auto') {
  const form = new FormData()
  form.append('file', file)
  form.append('format', format)
  return http.post('/api/system/v1/oj/problem/import', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  }) as Promise<any>
}

export function pageTestcase(params: any) {
  return http.get('/api/system/v1/oj/testcase/page', { params }) as Promise<any>
}

export function uploadTestcase(data: any) {
  return http.post('/api/system/v1/oj/testcase/upload', data) as Promise<any>
}

/** multipart zip 批量测例 */
export function uploadTestcaseZip(problemId: string, file: File) {
  const form = new FormData()
  form.append('problem_id', problemId)
  form.append('file', file)
  return http.post('/api/system/v1/oj/testcase/upload-zip', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  }) as Promise<any>
}

export function getTestcaseDetail(id: string) {
  return http.get('/api/system/v1/oj/testcase/detail', { params: { id } }) as Promise<any>
}

export function updateTestcase(data: any) {
  return http.post('/api/system/v1/oj/testcase/update', data) as Promise<any>
}

export function deleteTestcase(id: string) {
  return http.post('/api/system/v1/oj/testcase/delete', { id }) as Promise<any>
}

export function syncTestcase(problemId: string) {
  return http.post('/api/system/v1/oj/testcase/sync', { problem_id: problemId }) as Promise<any>
}

export function pageSubmission(params: any) {
  return http.get('/api/system/v1/oj/submission/page', { params }) as Promise<any>
}

export function getSubmissionDetail(id: string) {
  return http.get('/api/system/v1/oj/submission/detail', { params: { id } }) as Promise<any>
}

/** 管理端批量重测 */
export function rejudgeSubmission(ids: string[]) {
  return http.post('/api/system/v1/oj/submission/rejudge', { ids }) as Promise<any>
}

/** 管理端调试提交（草稿可用） */
export function debugSubmit(data: {
  problem_id: string
  language: string
  source_code: string
  submit_kind?: string
}) {
  return http.post('/api/system/v1/oj/problem/debug-submit', data) as Promise<any>
}

export function getDebugResult(id: string) {
  return http.get('/api/system/v1/oj/problem/debug-result', { params: { id } }) as Promise<any>
}
