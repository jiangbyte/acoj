import { http } from '@/lib/http'

/** 公开安全策略白名单（含空闲超时等） */
export function fetchPublicConfig() {
  return http.get('/api/system/v1/config/public') as Promise<any>
}

export function pageConfig(params: any) {
  return http.get('/api/system/v1/config/page', { params }) as Promise<any>
}

export function getConfigDetail(params: any) {
  return http.get('/api/system/v1/config/detail', { params }) as Promise<any>
}

export function updateConfig(items: any) {
  return http.post('/api/system/v1/config/update', { items }) as Promise<any>
}
