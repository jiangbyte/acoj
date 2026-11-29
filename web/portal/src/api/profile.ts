import { http } from '@/lib/http'

export function fetchMe() {
  return http.get('/api/portal/v1/profile/me') as Promise<any>
}
