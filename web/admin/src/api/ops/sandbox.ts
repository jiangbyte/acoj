import { http } from '@/lib/http'

export function fetchSandboxNodes() {
  return http.get('/api/v1/ops/sandbox/nodes') as Promise<any>
}

export function fetchSandboxOverview() {
  return http.get('/api/v1/ops/sandbox/overview') as Promise<any>
}

export function fetchSandboxQueue() {
  return http.get('/api/v1/ops/sandbox/queue') as Promise<any>
}
