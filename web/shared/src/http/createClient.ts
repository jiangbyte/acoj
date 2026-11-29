import axios, { type AxiosInstance, type CreateAxiosDefaults } from 'axios'

import { setupInterceptors, type HttpInterceptorOptions } from './interceptors'

/** 创建 Axios 实例；默认无 baseURL，完整路径由业务请求文件自行书写。 */
export function createHttpClient(
  axiosConfig: CreateAxiosDefaults = {},
  interceptorOptions: HttpInterceptorOptions = {},
): AxiosInstance {
  const client = axios.create({
    timeout: 30000,
    ...axiosConfig,
  })
  setupInterceptors(client, interceptorOptions)
  return client
}
