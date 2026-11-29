import { createHttpClient } from '@light/shared/http'

/** 门户 HTTP 客户端：公开页 401 不强制跳登录 */
export const http = createHttpClient(
  {},
  {
    isPublicPath: (path) =>
      path === '/' ||
      path === '/home' ||
      path.startsWith('/login') ||
      path.startsWith('/register'),
  },
)

export { createHttpClient } from '@light/shared/http'
