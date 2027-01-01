import { http } from '@/lib/http'

export function pageProblem(params: any) {
  return http.get('/api/v1/oj/problem/page', { params }) as Promise<any>
}

/** 个人中心：我做过的题库题（含是否 AC） */
export function pageMineProblem(params: any) {
  return http.get('/api/v1/oj/problem/mine/page', { params }) as Promise<any>
}

export function getProblemDetail(id: string) {
  return http.get('/api/v1/oj/problem/detail', { params: { id } }) as Promise<any>
}

/** 竞赛模块题面（需已报名） */
export function getContestProblemDetail(contestId: string, problemId: string) {
  return http.get('/api/v1/oj/contest/problem/detail', {
    params: { contest_id: contestId, problem_id: problemId },
  }) as Promise<any>
}

export function listCategories() {
  return http.get('/api/v1/oj/category/list') as Promise<any>
}

export function listTags() {
  return http.get('/api/v1/oj/tag/list') as Promise<any>
}

export function createSubmission(data: {
  request_id?: string
  problem_id: string
  language: string
  source_code: string
  /** formal=正式测例；sample=仅样例 */
  submit_kind?: 'formal' | 'sample'
  contest_id?: string
  /** 1=公开源码 0=私密；仅练习正式提交生效 */
  source_public?: '1' | '0'
}) {
  return http.post('/api/v1/oj/submission/create', data) as Promise<any>
}

export function pageContest(params: any) {
  return http.get('/api/v1/oj/contest/page', { params }) as Promise<any>
}

/** 个人中心：我报名过的竞赛 */
export function pageMineContest(params: any) {
  return http.get('/api/v1/oj/contest/mine/page', { params }) as Promise<any>
}

export function getContestDetail(id: string) {
  return http.get('/api/v1/oj/contest/detail', { params: { id } }) as Promise<any>
}

export function registerContest(data: { contest_id: string; password?: string }) {
  return http.post('/api/v1/oj/contest/register', data) as Promise<any>
}

export function unregisterContest(data: { contest_id: string }) {
  return http.post('/api/v1/oj/contest/unregister', data) as Promise<any>
}

export function pageContestRank(params: any) {
  return http.get('/api/v1/oj/contest/rank', { params }) as Promise<any>
}

export function getContestRankScroll(contestId: string) {
  return http.get('/api/v1/oj/contest/rank/scroll', {
    params: { contest_id: contestId },
  }) as Promise<any>
}

export function listContestAnnouncements(contestId: string) {
  return http.get('/api/v1/oj/contest/announcement/list', {
    params: { contest_id: contestId },
  }) as Promise<any>
}

export function pageContestQuestion(params: {
  contest_id: string
  page: string
  page_size: string
  mine_only?: string
}) {
  return http.get('/api/v1/oj/contest/question/page', { params }) as Promise<any>
}

export function createContestQuestion(data: {
  contest_id: string
  title: string
  content?: string
}) {
  return http.post('/api/v1/oj/contest/question/create', data) as Promise<any>
}

export function pageSubmission(params: any) {
  return http.get('/api/v1/oj/submission/page', { params }) as Promise<any>
}

/** 题库正式提交按日聚合（月历 / 热力图） */
export function getSubmissionCalendar(params: { from: string; to: string; user_id?: string }) {
  return http.get('/api/v1/oj/submission/calendar', { params }) as Promise<any>
}

/** 用户主页：近期竞赛（按观众可见性过滤） */
export function getUserRecentContests(params: { user_id: string; limit?: string }) {
  return http.get('/api/v1/oj/contest/user/recent', { params }) as Promise<any>
}

export function getSubmissionDetail(id: string) {
  return http.get('/api/v1/oj/submission/detail', { params: { id } }) as Promise<any>
}

/** 工作台：本题提交历史（精简字段，强制本人）。 */
export function pageWorkbenchHistory(params: {
  problem_id: string
  page: string
  page_size: string
  contest_id?: string
}) {
  return http.get('/api/v1/oj/workbench/submission/history', { params }) as Promise<any>
}

/** 工作台：评测结果摘要（无源码，测点仅聚合统计）。 */
export function getWorkbenchResult(id: string) {
  return http.get('/api/v1/oj/workbench/submission/result', { params: { id } }) as Promise<any>
}
