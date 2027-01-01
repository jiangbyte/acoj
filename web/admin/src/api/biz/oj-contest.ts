import { http } from '@/lib/http'

export function pageContest(params: any) {
  return http.get('/api/v1/oj/contest/page', { params }) as Promise<any>
}

export function getContestDetail(id: string) {
  return http.get('/api/v1/oj/contest/detail', { params: { id } }) as Promise<any>
}

export function createContest(data: any) {
  return http.post('/api/v1/oj/contest/create', data) as Promise<any>
}

export function updateContest(data: any) {
  return http.post('/api/v1/oj/contest/update', data) as Promise<any>
}

export function publishContest(id: string) {
  return http.post('/api/v1/oj/contest/publish', { id }) as Promise<any>
}

export function endContest(id: string) {
  return http.post('/api/v1/oj/contest/end', { id }) as Promise<any>
}

export function deleteContest(ids: string[]) {
  return http.post('/api/v1/oj/contest/delete', { ids }) as Promise<any>
}

export function bindContestProblems(data: { contest_id: string; problems: any[] }) {
  return http.post('/api/v1/oj/contest/problem-bind', data) as Promise<any>
}

export function pageContestRegistration(params: any) {
  return http.get('/api/v1/oj/contest/registration/page', { params }) as Promise<any>
}

export function forceUnregister(data: { contest_id: string; user_id: string }) {
  return http.post('/api/v1/oj/contest/registration/unregister', data) as Promise<any>
}

export function inviteContestUsers(data: { contest_id: string; user_ids: string[] }) {
  return http.post('/api/v1/oj/contest/registration/invite', data) as Promise<any>
}

export function pageContestRank(params: any) {
  return http.get('/api/v1/oj/contest/rank', { params }) as Promise<any>
}

export function getContestRankScroll(contestId: string) {
  return http.get('/api/v1/oj/contest/rank/scroll', {
    params: { contest_id: contestId },
  }) as Promise<any>
}

export function pageContestAnnouncement(params: any) {
  return http.get('/api/v1/oj/contest/announcement/page', { params }) as Promise<any>
}

export function createContestAnnouncement(data: {
  contest_id: string
  title: string
  content?: string
}) {
  return http.post('/api/v1/oj/contest/announcement/create', data) as Promise<any>
}

export function updateContestAnnouncement(data: { id: string; title?: string; content?: string }) {
  return http.post('/api/v1/oj/contest/announcement/update', data) as Promise<any>
}

export function deleteContestAnnouncement(id: string) {
  return http.post('/api/v1/oj/contest/announcement/delete', { id }) as Promise<any>
}

export function publishContestAnnouncement(id: string) {
  return http.post('/api/v1/oj/contest/announcement/publish', { id }) as Promise<any>
}

export function pageContestQuestion(params: any) {
  return http.get('/api/v1/oj/contest/question/page', { params }) as Promise<any>
}

export function replyContestQuestion(data: {
  id: string
  reply_content: string
  is_public?: string
}) {
  return http.post('/api/v1/oj/contest/question/reply', data) as Promise<any>
}

/** 一键开始竞赛查重 */
export function runContestSimilarity(data: {
  request_id?: string
  retry_job_id?: string
  contest_id: string
  problem_id?: string
  threshold?: string
}) {
  return http.post('/api/v1/oj/contest/similarity/run', data) as Promise<any>
}

/** 查重批次进度 / 历史 */
export function getContestSimilarityStatus(params: { contest_id: string; batch_id?: string }) {
  return http.get('/api/v1/oj/contest/similarity/status', { params }) as Promise<any>
}

/** 可疑对报告分页 */
export function pageContestSimilarityReport(params: any) {
  return http.get('/api/v1/oj/contest/similarity/report/page', { params }) as Promise<any>
}

/** 可疑对双栏详情 */
export function getContestSimilarityPairDetail(params: {
  contest_id: string
  batch_id: string
  problem_id: string
  language: string
  submission_a_id: string
  submission_b_id: string
}) {
  return http.get('/api/v1/oj/contest/similarity/pair/detail', { params }) as Promise<any>
}
