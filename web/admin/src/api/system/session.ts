import { http } from '@/lib/http'

export function fetchSessionStats() {
  return http.get('/api/system/v1/session/stats') as Promise<any>
}

export function pageSession(params: Record<string, any>) {
  return http.get('/api/system/v1/session/page', { params }) as Promise<any>
}

export function listSessionTokens(params: { realm: string; user_id: string }) {
  return http.get('/api/system/v1/session/tokens', { params }) as Promise<any>
}

export function kickSession(data: { realm: string; user_id: string; token?: string }) {
  return http.post('/api/system/v1/session/kick', data) as Promise<any>
}
