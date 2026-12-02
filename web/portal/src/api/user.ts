import { http } from '@/lib/http'

/** 公开用户主页（按用户 ID；不含登录名）。 */
export function getUserPublic(id: string) {
  return http.get('/api/portal/v1/user/public', { params: { id } }) as Promise<any>
}

export function publicAvatarUrl(userId: string, version?: string) {
  const q = new URLSearchParams({ id: userId })
  if (version) q.set('v', version)
  return `/api/portal/v1/profile/avatar?${q.toString()}`
}
