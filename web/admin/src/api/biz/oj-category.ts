import { http } from '@/lib/http'

export function createCategory(data: { name: string; sort?: string }) {
  return http.post('/api/system/v1/oj/category/create', data) as Promise<any>
}

export function updateCategory(data: { id: string; name?: string; sort?: string }) {
  return http.post('/api/system/v1/oj/category/update', data) as Promise<any>
}

export function deleteCategory(ids: string[]) {
  return http.post('/api/system/v1/oj/category/delete', { ids }) as Promise<any>
}

export function pageCategory(params: any) {
  return http.get('/api/system/v1/oj/category/page', { params }) as Promise<any>
}

/** 题目编辑/筛选用轻量分类下拉（需 oj:problem:page） */
export function listCategoryOptions() {
  return http.get('/api/system/v1/oj/category/options') as Promise<any>
}
