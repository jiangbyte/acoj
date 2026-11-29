<script setup lang="ts">
/**
 * 门户注册页：用户名/昵称/密码/确认密码/验证码，成功后跳转登录。
 */
import { message } from 'antdv-next'
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { fetchCaptcha } from '@/api/auth'
import { fetchPublicConfig } from '@/api/config'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const captchaId = ref('')
const captchaImage = ref('')
const policy = reactive({ minLen: 8, complexity: true })

const form = reactive({
  username: '',
  password: '',
  confirm_password: '',
  captcha_code: '',
})

/** 刷新图形验证码。 */
async function loadCaptcha() {
  try {
    const data = await fetchCaptcha()
    captchaId.value = data.captcha_id
    const img = data.captcha_image || ''
    captchaImage.value = img.startsWith('data:') ? img : `data:image/png;base64,${img}`
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '验证码加载失败')
  }
}

/** 拉取公开密码策略提示。 */
async function loadPolicy() {
  try {
    const data = await fetchPublicConfig()
    const items = data?.items || []
    const map: Record<string, string> = {}
    for (const it of items) {
      if (it?.config_key) map[it.config_key] = String(it.config_value ?? '')
    }
    const minLen = Number(map['auth.password_min_len'])
    if (Number.isFinite(minLen) && minLen > 0) policy.minLen = minLen
    const complexity = map['auth.password_complexity_enabled']
    if (complexity != null && complexity !== '') {
      policy.complexity = complexity === 'true' || complexity === '1'
    }
  } catch {
    // 策略拉取失败不阻断注册
  }
}

/**
 * 提交注册。
 */
async function onSubmit() {
  if (loading.value) return
  // 1. 前端基础校验
  if (!form.username || !form.password || !form.confirm_password || !form.captcha_code) {
    message.warning('请填写完整注册信息')
    return
  }
  if (form.username.trim().length < 3 || form.username.trim().length > 32) {
    message.warning('用户名长度为 3～32 个字符')
    return
  }
  if (form.password !== form.confirm_password) {
    message.warning('两次输入的密码不一致')
    return
  }
  if (form.password.length < policy.minLen) {
    message.warning(`密码长度至少 ${policy.minLen} 位`)
    return
  }
  if (policy.complexity) {
    const ok =
      /[a-z]/.test(form.password) &&
      /[A-Z]/.test(form.password) &&
      /\d/.test(form.password) &&
      /[^A-Za-z0-9]/.test(form.password)
    if (!ok) {
      message.warning('密码需同时包含大小写字母、数字和特殊字符')
      return
    }
  }
  // 2. 调注册接口
  loading.value = true
  try {
    await userStore.register({
      username: form.username.trim(),
      password: form.password,
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
    })
    message.success('注册成功，请登录')
    await router.replace('/login')
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '注册失败')
    form.captcha_code = ''
    await loadCaptcha()
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadCaptcha()
  loadPolicy()
})
</script>

<template>
  <div class="login-bg">
    <div class="login-card">
      <div class="login-welcome">
        <div class="welcome-copy">
          <p class="welcome-title">欢迎注册 LIGHT</p>
          <p class="welcome-sub">轻量 · 简洁 · 安全的业务门户</p>
        </div>
      </div>
      <div class="login-form-pane">
        <h2 class="login-form-title">账号注册</h2>
        <AForm layout="vertical" @finish="onSubmit" @submit.prevent="onSubmit">
          <AFormItem label="用户名">
            <AInput
              v-model:value="form.username"
              size="large"
              placeholder="3～32 个字符"
              allow-clear
            />
          </AFormItem>
          <AFormItem label="密码">
            <AInputPassword
              v-model:value="form.password"
              size="large"
              placeholder="请输入密码"
              autocomplete="new-password"
            />
          </AFormItem>
          <AFormItem label="确认密码">
            <AInputPassword
              v-model:value="form.confirm_password"
              size="large"
              placeholder="请再次输入密码"
              autocomplete="new-password"
            />
          </AFormItem>
          <AFormItem label="验证码">
            <div class="captcha-row">
              <AInput
                v-model:value="form.captcha_code"
                size="large"
                placeholder="请输入验证码"
                @press-enter="onSubmit"
              />
              <img
                class="captcha-img"
                :src="captchaImage"
                alt="验证码"
                title="点击刷新"
                @click="loadCaptcha"
              />
            </div>
          </AFormItem>
          <AButton
            type="primary"
            html-type="button"
            size="large"
            block
            :loading="loading"
            @click="onSubmit"
          >
            注册
          </AButton>
          <div class="auth-switch">
            已有账号？
            <RouterLink to="/login">去登录</RouterLink>
          </div>
        </AForm>
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.login-bg {
  box-sizing: border-box;
  display: flex;
  min-height: 100vh;
  min-height: 100dvh;
  align-items: center;
  justify-content: center;
  padding: 24px;
  padding-top: max(24px, env(safe-area-inset-top, 0px));
  padding-bottom: max(24px, env(safe-area-inset-bottom, 0px));
  padding-left: max(16px, env(safe-area-inset-left, 0px));
  padding-right: max(16px, env(safe-area-inset-right, 0px));
  background-image: url('@/assets/images/login/login-bg.png');
  background-size: cover;
  background-position: center;
}

.login-card {
  display: flex;
  width: 100%;
  max-width: 888px;
  min-height: 600px;
  overflow: hidden;
  background: #fff;
  box-shadow:
    0 4px 16px rgba(47, 84, 150, 0.08),
    0 18px 48px rgba(36, 72, 140, 0.16);

  @media (max-width: 860px) {
    min-height: 0;
    flex-direction: column;
    border-radius: 12px;
  }
}

.login-welcome {
  position: relative;
  width: 444px;
  flex-shrink: 0;
  background-image: url('@/assets/images/login/left-bg1.png');
  background-size: cover;
  background-position: center;

  @media (max-width: 860px) {
    display: none;
  }
}

.welcome-copy {
  position: absolute;
  top: 82px;
  right: 28px;
  left: 28px;
  text-align: center;
}

.welcome-title {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  line-height: 30px;
  letter-spacing: 0.4px;
  color: #1e293b;
}

.welcome-sub {
  margin: 8px 0 0;
  font-size: 14px;
  font-weight: 400;
  line-height: 22px;
  letter-spacing: 0.6px;
  color: #64748b;
}

.login-form-pane {
  display: flex;
  width: 444px;
  flex-direction: column;
  justify-content: center;
  padding: 34px 42px;

  @media (max-width: 860px) {
    width: 100%;
    padding: 28px 20px 24px;
  }
}

.login-form-title {
  margin-bottom: 28px;
  font-size: 20px;
  font-weight: 600;
  color: #1e1e1e;
  text-align: center;

  @media (max-width: 860px) {
    margin-bottom: 20px;
    font-size: 18px;
  }
}

.captcha-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 12px;
}

.captcha-img {
  width: 120px;
  height: 40px;
  flex-shrink: 0;
  cursor: pointer;
  border: 1px solid #e5e7eb;
  object-fit: contain;
  background: #f8fafc;

  @media (max-width: 860px) {
    width: 100px;
    height: 40px;
  }
}

.auth-switch {
  margin-top: 16px;
  text-align: center;
  font-size: 14px;
  color: rgba(0, 0, 0, 0.55);

  a {
    color: #1677ff;
  }
}
</style>
