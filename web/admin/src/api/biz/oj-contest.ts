import { http } from '@/lib/http'

export function pageContest(params: any) {
  return http.get('/api/system/v1/oj/contest/page', { params }) as Promise<any>
}

export function getContestDetail(id: string) {
  return http.get('/api/system/v1/oj/contest/detail', { params: { id } }) as Promise<any>
}

export function createContest(data: any) {
  return http.post('/api/system/v1/oj/contest/create', data) as Promise<any>
}

export function updateContest(data: any) {
  return http.post('/api/system/v1/oj/contest/update', data) as Promise<any>
}

export function publishContest(id: string) {
  return http.post('/api/system/v1/oj/contest/publish', { id }) as Promise<any>
}

export function endContest(id: string) {
  return http.post('/api/system/v1/oj/contest/end', { id }) as Promise<any>
}

export function deleteContest(ids: string[]) {
  return http.post('/api/system/v1/oj/contest/delete', { ids }) as Promise<any>
}

export function bindContestProblems(data: { contest_id: string; problems: any[] }) {
  return http.post('/api/system/v1/oj/contest/problem-bind', data) as Promise<any>
}

export function pageContestRegistration(params: any) {
  return http.get('/api/system/v1/oj/contest/registration/page', { params }) as Promise<any>
}

export function forceUnregister(data: { contest_id: string; user_id: string }) {
  return http.post('/api/system/v1/oj/contest/registration/unregister', data) as Promise<any>
}

export function inviteContestUsers(data: { contest_id: string; user_ids: string[] }) {
  return http.post('/api/system/v1/oj/contest/registration/invite', data) as Promise<any>
}

export function pageContestRank(params: any) {
  return http.get('/api/system/v1/oj/contest/rank', { params }) as Promise<any>
}
