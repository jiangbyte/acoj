import { http } from '@/lib/http'

export function createTag(data: { name: string }) {
  return http.post('/api/system/v1/oj/tag/create', data) as Promise<any>
}

export function updateTag(data: { id: string; name: string }) {
  return http.post('/api/system/v1/oj/tag/update', data) as Promise<any>
}

export function deleteTag(ids: string[]) {
  return http.post('/api/system/v1/oj/tag/delete', { ids }) as Promise<any>
}

export function pageTag(params: any) {
  return http.get('/api/system/v1/oj/tag/page', { params }) as Promise<any>
}

/** 题目编辑用轻量标签下拉（需 oj:problem:page） */
export function listTagOptions() {
  return http.get('/api/system/v1/oj/tag/options') as Promise<any>
}
