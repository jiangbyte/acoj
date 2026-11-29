import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import * as authApi from '@/api/auth'
import {
  clearToken,
  getToken,
  getUserInfo,
  setToken,
  setUserInfo,
} from '@/lib/auth-token'
import { encryptPassword } from '@/lib/crypto/sm2'

type LoginUser = {
  id: string
  username: string
  nickname: string
}

const MUST_CHANGE_KEY = 'must_change_password'

/**
 * 登录态：token、用户信息、登录/退出流程（对齐 admin user store，无 RBAC）。
 */
export const useUserStore = defineStore('user', () => {
  const token = ref(getToken())
  const userInfo = ref<LoginUser | null>(getUserInfo<LoginUser>())
  const mustChangePassword = ref(localStorage.getItem(MUST_CHANGE_KEY) === '1')

  const isLogin = computed(() => Boolean(token.value))

  /** 拉取公钥后 SM2 加密密码并登录，成功后写入 token。 */
  async function login(payload: {
    username: string
    password: string
    captcha_id: string
    captcha_code: string
  }) {
    // 1. 取公钥并加密密码
    const { public_key } = await authApi.fetchPublicKey()
    const cipher = encryptPassword(payload.password, public_key)
    // 2. 提交登录
    const data = await authApi.login({
      username: payload.username,
      password: cipher,
      captcha_id: payload.captcha_id,
      captcha_code: payload.captcha_code,
    })
    // 3. 持久化 token 与用户信息
    setToken(data.token)
    setUserInfo(data.user)
    token.value = data.token
    userInfo.value = data.user
    const must = data.must_change_password === '1' || data.must_change_password === 1
    mustChangePassword.value = must
    localStorage.setItem(MUST_CHANGE_KEY, must ? '1' : '0')
    return data
  }

  /** 自助注册：加密密码后提交，成功不写 token。 */
  async function register(payload: {
    username: string
    password: string
    captcha_id: string
    captcha_code: string
  }) {
    // 1. 取公钥并加密密码
    const { public_key } = await authApi.fetchPublicKey()
    const cipher = encryptPassword(payload.password, public_key)
    // 2. 提交注册（昵称由后端随机生成）
    await authApi.register({
      username: payload.username,
      password: cipher,
      captcha_id: payload.captcha_id,
      captcha_code: payload.captcha_code,
    })
  }

  /** 退出：尽量调后端注销，并清空本地会话。 */
  async function logout(callApi = true) {
    if (callApi && token.value) {
      try {
        await authApi.logout()
      } catch {
        // 忽略网络失败，本地仍要清会话
      }
    }
    clearToken()
    localStorage.removeItem(MUST_CHANGE_KEY)
    token.value = ''
    userInfo.value = null
    mustChangePassword.value = false
  }

  function hydrateFromStorage() {
    token.value = getToken()
    userInfo.value = getUserInfo<LoginUser>()
    mustChangePassword.value = localStorage.getItem(MUST_CHANGE_KEY) === '1'
  }

  function clearMustChange() {
    mustChangePassword.value = false
    localStorage.setItem(MUST_CHANGE_KEY, '0')
  }

  return {
    token,
    userInfo,
    mustChangePassword,
    isLogin,
    login,
    register,
    logout,
    hydrateFromStorage,
    clearMustChange,
  }
})
