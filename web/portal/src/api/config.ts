import { http } from '@/lib/http'

/** 公开配置白名单；每次请求绕过浏览器缓存，拿到刚保存的值。 */
export function fetchPublicConfig() {
  return http.get('/api/v1/config/public', {
    params: { _t: Date.now() },
    headers: { 'Cache-Control': 'no-cache', Pragma: 'no-cache' },
  }) as Promise<any>
}
