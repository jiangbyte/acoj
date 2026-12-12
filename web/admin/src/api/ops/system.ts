import { http } from '@/lib/http'

export function fetchSystemOverview() {
  return http.get('/api/v1/ops/system/overview') as Promise<any>
}

export function pageSystemAlert(params: Record<string, any>) {
  return http.get('/api/v1/ops/system/alert/page', { params }) as Promise<any>
}

export function ackSystemAlert(data: { id: string }) {
  return http.post('/api/v1/ops/system/alert/ack', data) as Promise<any>
}
