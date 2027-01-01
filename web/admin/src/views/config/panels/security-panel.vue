<script setup lang="ts">
/**
 * 系统配置-安全策略表单：按 section 渲染登录/密码/验证码/OTP/审计/限流，保存走专用接口。
 */
import { message } from 'antdv-next'
import { reactive, ref } from 'vue'

import { pageSecurityConfig, updateSecurityConfig } from '@/api/system/security-config'
import { notifyPublicConfigChanged } from '@/composables/use-public-policy'
import { fetchAllPages } from '@/lib/ui/fetch-all-pages'

const props = defineProps<{
  section: 'login' | 'password' | 'captcha' | 'otp' | 'audit' | 'ratelimit'
}>()

/** 安全分组全部运行时键；会话分钟保存时换算为秒 */
const KEY = {
  maxFail: 'auth.max_fail_attempts',
  lockMinutes: 'auth.lock_minutes',
  tokenTtlSeconds: 'auth.token_ttl_seconds',
  idleTimeoutSeconds: 'auth.idle_timeout_seconds',
  maxConcurrentSessions: 'auth.max_concurrent_sessions',
  sessionBindIP: 'auth.session_bind_ip',
  sessionBindUA: 'auth.session_bind_ua',
  passwordComplexity: 'auth.password_complexity_enabled',
  passwordMinLen: 'auth.password_min_len',
  passwordExpireDays: 'auth.password_expire_days',
  passwordHistory: 'auth.password_history_count',
  captchaTtl: 'captcha.ttl_seconds',
  captchaLen: 'captcha.length',
  otpTtl: 'otp.email_ttl_seconds',
  otpLen: 'otp.email_length',
  otpInterval: 'otp.send_interval_seconds',
  auditEnabled: 'audit.enabled',
  auditLoginEnabled: 'audit.login.enabled',
  auditReadEnabled: 'audit.read_enabled',
  auditParamsEnabled: 'audit.params.enabled',
  auditParamMaxLength: 'audit.param.max_length',
  rlPeriod: 'ratelimit.period_seconds',
  rlBLogin: 'ratelimit.b.login_quota',
  rlBCaptcha: 'ratelimit.b.captcha_quota',
  rlBPubkey: 'ratelimit.b.public_key_quota',
  rlCLogin: 'ratelimit.c.login_quota',
  rlCCaptcha: 'ratelimit.c.captcha_quota',
  rlCPubkey: 'ratelimit.c.public_key_quota',
} as const

const loading = ref(false)
const submitting = ref(false)
const formRef = ref()

const formState = reactive({
  maxFail: 5,
  lockMinutes: 30,
  tokenMinutes: 1440,
  idleMinutes: 30,
  maxConcurrentSessions: 5,
  sessionBindIP: true,
  sessionBindUA: false,
  passwordComplexity: true,
  passwordMinLen: 8,
  passwordExpireDays: 90,
  passwordHistory: 5,
  captchaTtl: 120,
  captchaLen: 4,
  otpTtl: 300,
  otpLen: 6,
  otpInterval: 60,
  auditEnabled: true,
  auditLoginEnabled: true,
  auditReadEnabled: true,
  auditParamsEnabled: true,
  auditParamMaxLength: 2000,
  rlPeriod: 60,
  rlBLogin: 20,
  rlBCaptcha: 60,
  rlBPubkey: 60,
  rlCLogin: 20,
  rlCCaptcha: 60,
  rlCPubkey: 60,
})

function parseBool(v: string | undefined, def = false) {
  if (v == null || v === '') return def
  return v === 'true' || v === '1'
}

function parseIntSafe(v: string | undefined, def: number) {
  const n = Number(v)
  return Number.isFinite(n) ? n : def
}

function boolText(v: boolean) {
  return v ? 'true' : 'false'
}

async function load() {
  loading.value = true
  try {
    const items = await fetchAllPages((current, size) =>
      pageSecurityConfig({ current, size }),
    )
    const map: Record<string, string> = {}
    for (const it of items) {
      if (it?.config_key) map[it.config_key] = String(it.config_value ?? '')
    }
    formState.maxFail = parseIntSafe(map[KEY.maxFail], 5)
    formState.lockMinutes = parseIntSafe(map[KEY.lockMinutes], 30)
    const ttlSec = parseIntSafe(map[KEY.tokenTtlSeconds], 86400)
    formState.tokenMinutes = Math.max(1, Math.round(ttlSec / 60))
    const idleSec = parseIntSafe(map[KEY.idleTimeoutSeconds], 1800)
    formState.idleMinutes = Math.max(0, Math.round(idleSec / 60))
    formState.maxConcurrentSessions = parseIntSafe(map[KEY.maxConcurrentSessions], 5)
    formState.sessionBindIP = parseBool(map[KEY.sessionBindIP], true)
    formState.sessionBindUA = parseBool(map[KEY.sessionBindUA], false)
    formState.passwordComplexity = parseBool(map[KEY.passwordComplexity], true)
    formState.passwordMinLen = parseIntSafe(map[KEY.passwordMinLen], 8)
    formState.passwordExpireDays = parseIntSafe(map[KEY.passwordExpireDays], 90)
    formState.passwordHistory = parseIntSafe(map[KEY.passwordHistory], 5)
    formState.captchaTtl = parseIntSafe(map[KEY.captchaTtl], 120)
    formState.captchaLen = parseIntSafe(map[KEY.captchaLen], 4)
    formState.otpTtl = parseIntSafe(map[KEY.otpTtl], 300)
    formState.otpLen = parseIntSafe(map[KEY.otpLen], 6)
    formState.otpInterval = parseIntSafe(map[KEY.otpInterval], 60)
    formState.auditEnabled = parseBool(map[KEY.auditEnabled], true)
    formState.auditLoginEnabled = parseBool(map[KEY.auditLoginEnabled], true)
    formState.auditReadEnabled = parseBool(map[KEY.auditReadEnabled], true)
    formState.auditParamsEnabled = parseBool(map[KEY.auditParamsEnabled], true)
    formState.auditParamMaxLength = parseIntSafe(map[KEY.auditParamMaxLength], 2000)
    formState.rlPeriod = parseIntSafe(map[KEY.rlPeriod], 60)
    formState.rlBLogin = parseIntSafe(map[KEY.rlBLogin], 20)
    formState.rlBCaptcha = parseIntSafe(map[KEY.rlBCaptcha], 60)
    formState.rlBPubkey = parseIntSafe(map[KEY.rlBPubkey], 60)
    formState.rlCLogin = parseIntSafe(map[KEY.rlCLogin], 20)
    formState.rlCCaptcha = parseIntSafe(map[KEY.rlCCaptcha], 60)
    formState.rlCPubkey = parseIntSafe(map[KEY.rlCPubkey], 60)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载安全配置失败')
  } finally {
    loading.value = false
  }
}

function sectionItems() {
  const ttlSeconds = Math.round(Number(formState.tokenMinutes) * 60)
  const idleSeconds = Math.round(Number(formState.idleMinutes) * 60)
  switch (props.section) {
    case 'login':
      if (idleSeconds > 0 && idleSeconds > ttlSeconds) {
        throw new Error('空闲超时不能大于会话有效期')
      }
      return [
        { config_key: KEY.maxFail, config_value: String(formState.maxFail) },
        { config_key: KEY.lockMinutes, config_value: String(formState.lockMinutes) },
        { config_key: KEY.tokenTtlSeconds, config_value: String(ttlSeconds) },
        { config_key: KEY.idleTimeoutSeconds, config_value: String(idleSeconds) },
        {
          config_key: KEY.maxConcurrentSessions,
          config_value: String(formState.maxConcurrentSessions),
        },
        { config_key: KEY.sessionBindIP, config_value: boolText(formState.sessionBindIP) },
        { config_key: KEY.sessionBindUA, config_value: boolText(formState.sessionBindUA) },
      ]
    case 'password':
      return [
        { config_key: KEY.passwordComplexity, config_value: boolText(formState.passwordComplexity) },
        { config_key: KEY.passwordMinLen, config_value: String(formState.passwordMinLen) },
        { config_key: KEY.passwordExpireDays, config_value: String(formState.passwordExpireDays) },
        { config_key: KEY.passwordHistory, config_value: String(formState.passwordHistory) },
      ]
    case 'captcha':
      return [
        { config_key: KEY.captchaTtl, config_value: String(formState.captchaTtl) },
        { config_key: KEY.captchaLen, config_value: String(formState.captchaLen) },
      ]
    case 'otp':
      return [
        { config_key: KEY.otpTtl, config_value: String(formState.otpTtl) },
        { config_key: KEY.otpLen, config_value: String(formState.otpLen) },
        { config_key: KEY.otpInterval, config_value: String(formState.otpInterval) },
      ]
    case 'audit':
      return [
        { config_key: KEY.auditEnabled, config_value: boolText(formState.auditEnabled) },
        { config_key: KEY.auditLoginEnabled, config_value: boolText(formState.auditLoginEnabled) },
        { config_key: KEY.auditReadEnabled, config_value: boolText(formState.auditReadEnabled) },
        { config_key: KEY.auditParamsEnabled, config_value: boolText(formState.auditParamsEnabled) },
        { config_key: KEY.auditParamMaxLength, config_value: String(formState.auditParamMaxLength) },
      ]
    default:
      return [
        { config_key: KEY.rlPeriod, config_value: String(formState.rlPeriod) },
        { config_key: KEY.rlBLogin, config_value: String(formState.rlBLogin) },
        { config_key: KEY.rlBCaptcha, config_value: String(formState.rlBCaptcha) },
        { config_key: KEY.rlBPubkey, config_value: String(formState.rlBPubkey) },
        { config_key: KEY.rlCLogin, config_value: String(formState.rlCLogin) },
        { config_key: KEY.rlCCaptcha, config_value: String(formState.rlCCaptcha) },
        { config_key: KEY.rlCPubkey, config_value: String(formState.rlCPubkey) },
      ]
  }
}

async function save() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  submitting.value = true
  try {
    await updateSecurityConfig(sectionItems())
    notifyPublicConfigChanged()
    message.success('保存成功')
    await load()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

defineExpose({ load, save, loading, submitting })
</script>

<template>
  <AForm ref="formRef" :model="formState" layout="vertical">
    <div class="panel">
      <ARow v-if="section === 'login'" :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem
            label="最大连续登录失败次数"
            name="maxFail"
            required
            :rules="[{ required: true, message: '请输入失败次数' }]"
          >
            <AInputNumber
              v-model:value="formState.maxFail"
              :min="1"
              :max="20"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
            <div class="hint">连续登录失败超过该次数后锁定账号；默认 5 次</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="连续登录失败锁定分钟"
            name="lockMinutes"
            required
            :rules="[{ required: true, message: '请输入锁定分钟' }]"
          >
            <AInputNumber
              v-model:value="formState.lockMinutes"
              :min="1"
              :max="1440"
              :precision="0"
              class="field-control"
              addon-after="分钟"
            />
            <div class="hint">连续登录失败锁定时长；默认 30 分钟</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="会话 Token 有效期"
            name="tokenMinutes"
            required
            :rules="[{ required: true, message: '请输入会话有效期' }]"
          >
            <AInputNumber
              v-model:value="formState.tokenMinutes"
              :min="1"
              :max="10080"
              :precision="0"
              class="field-control"
              addon-after="分钟"
            />
            <div class="hint">
              对应 auth.token_ttl_seconds；例如 60 表示 1 小时后需重新登录；默认 1440
              分钟
            </div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="会话空闲超时"
            name="idleMinutes"
            required
            :rules="[{ required: true, message: '请输入空闲超时' }]"
          >
            <AInputNumber
              v-model:value="formState.idleMinutes"
              :min="0"
              :max="1440"
              :precision="0"
              class="field-control"
              addon-after="分钟"
            />
            <div class="hint">
              无操作超过该时长自动失效；0 表示关闭空闲检测；默认 30
              分钟；不得超过会话有效期
            </div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="单账号最大并发会话"
            name="maxConcurrentSessions"
            required
            :rules="[{ required: true, message: '请输入并发上限' }]"
          >
            <AInputNumber
              v-model:value="formState.maxConcurrentSessions"
              :min="0"
              :max="50"
              :precision="0"
              class="field-control"
              addon-after="个"
            />
            <div class="hint">超过上限时踢掉最早登录的会话；0 表示不限制；默认 5</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="会话绑定登录 IP" name="sessionBindIP">
            <ASwitch
              v-model:checked="formState.sessionBindIP"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">开启后请求 IP 与登录 IP 不一致将吊销当前会话；默认开启</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="会话绑定 User-Agent" name="sessionBindUA">
            <ASwitch
              v-model:checked="formState.sessionBindUA"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">开启后请求 UA 与登录 UA 不一致将吊销当前会话；默认关闭</div>
          </AFormItem>
        </ACol>
      </ARow>

      <ARow v-else-if="section === 'password'" :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem label="开启密码复杂度" name="passwordComplexity">
            <ASwitch
              v-model:checked="formState.passwordComplexity"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">开启后密码需同时包含大小写字母、数字和特殊字符</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="密码最小长度"
            name="passwordMinLen"
            required
            :rules="[{ required: true, message: '请输入密码最小长度' }]"
          >
            <AInputNumber
              v-model:value="formState.passwordMinLen"
              :min="6"
              :max="64"
              :precision="0"
              class="field-control"
              addon-after="位"
            />
            <div class="hint">新建/修改密码时的最小长度；默认 8 位</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="密码过期天数"
            name="passwordExpireDays"
            required
            :rules="[{ required: true, message: '请输入密码过期天数' }]"
          >
            <AInputNumber
              v-model:value="formState.passwordExpireDays"
              :min="0"
              :max="3650"
              :precision="0"
              class="field-control"
              addon-after="天"
            />
            <div class="hint">超过该天数需强制修改；0 表示不过期；默认 90 天</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="禁止复用历史密码条数"
            name="passwordHistory"
            required
            :rules="[{ required: true, message: '请输入历史密码条数' }]"
          >
            <AInputNumber
              v-model:value="formState.passwordHistory"
              :min="0"
              :max="24"
              :precision="0"
              class="field-control"
              addon-after="条"
            />
            <div class="hint">禁止与最近 N 次历史密码相同；0 表示不限制</div>
          </AFormItem>
        </ACol>
      </ARow>

      <ARow v-else-if="section === 'captcha'" :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem
            label="验证码有效期"
            name="captchaTtl"
            required
            :rules="[{ required: true, message: '请输入验证码有效期' }]"
          >
            <AInputNumber
              v-model:value="formState.captchaTtl"
              :min="30"
              :max="600"
              :precision="0"
              class="field-control"
              addon-after="秒"
            />
            <div class="hint">图形验证码有效时间；默认 120 秒</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="验证码位数"
            name="captchaLen"
            required
            :rules="[{ required: true, message: '请输入验证码位数' }]"
          >
            <AInputNumber
              v-model:value="formState.captchaLen"
              :min="4"
              :max="8"
              :precision="0"
              class="field-control"
              addon-after="位"
            />
            <div class="hint">图形验证码字符数；默认 4 位</div>
          </AFormItem>
        </ACol>
      </ARow>

      <ARow v-else-if="section === 'otp'" :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem
            label="邮件验证码有效期"
            name="otpTtl"
            required
            :rules="[{ required: true, message: '请输入邮件验证码有效期' }]"
          >
            <AInputNumber
              v-model:value="formState.otpTtl"
              :min="60"
              :max="1800"
              :precision="0"
              class="field-control"
              addon-after="秒"
            />
            <div class="hint">登录/绑定邮箱验证码有效时间；默认 300 秒</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="邮件验证码位数"
            name="otpLen"
            required
            :rules="[{ required: true, message: '请输入邮件验证码位数' }]"
          >
            <AInputNumber
              v-model:value="formState.otpLen"
              :min="4"
              :max="8"
              :precision="0"
              class="field-control"
              addon-after="位"
            />
            <div class="hint">邮件验证码数字位数；默认 6 位</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="发码最小间隔"
            name="otpInterval"
            required
            :rules="[{ required: true, message: '请输入发码间隔' }]"
          >
            <AInputNumber
              v-model:value="formState.otpInterval"
              :min="10"
              :max="600"
              :precision="0"
              class="field-control"
              addon-after="秒"
            />
            <div class="hint">同一目标两次发码的最小间隔；默认 60 秒</div>
          </AFormItem>
        </ACol>
      </ARow>

      <ARow v-else-if="section === 'audit'" :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem label="记录操作审计" name="auditEnabled">
            <ASwitch
              v-model:checked="formState.auditEnabled"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">关闭后写操作与敏感只读均不落操作日志</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="记录登录审计" name="auditLoginEnabled">
            <ASwitch
              v-model:checked="formState.auditLoginEnabled"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">关闭后登录、退出与找回重置不再写登录日志</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="记录敏感只读审计" name="auditReadEnabled">
            <ASwitch
              v-model:checked="formState.auditReadEnabled"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">开启后记录会话列表、下载地址等敏感只读操作</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="记录请求参数" name="auditParamsEnabled">
            <ASwitch
              v-model:checked="formState.auditParamsEnabled"
              checked-children="开启"
              un-checked-children="关闭"
            />
            <div class="hint">开启后写入脱敏后的请求参数预览</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="审计参数最大长度"
            name="auditParamMaxLength"
            required
            :rules="[{ required: true, message: '请输入参数最大长度' }]"
          >
            <AInputNumber
              v-model:value="formState.auditParamMaxLength"
              :min="0"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="字"
            />
            <div class="hint">脱敏预览截断长度；0 表示不记录参数内容；默认 2000</div>
          </AFormItem>
        </ACol>
      </ARow>

      <ARow v-else :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem
            label="限流周期"
            name="rlPeriod"
            required
            :rules="[{ required: true, message: '请输入限流周期' }]"
          >
            <AInputNumber
              v-model:value="formState.rlPeriod"
              :min="1"
              :max="3600"
              :precision="0"
              class="field-control"
              addon-after="秒"
            />
            <div class="hint">B/C 端共用周期窗口；默认 60 秒</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <div class="section-title">B 端（管理端）配额</div>
        </ACol>
        <ACol :span="24">
          <AFormItem label="登录/发码/找回配额" name="rlBLogin" required>
            <AInputNumber
              v-model:value="formState.rlBLogin"
              :min="1"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="图形验证码配额" name="rlBCaptcha" required>
            <AInputNumber
              v-model:value="formState.rlBCaptcha"
              :min="1"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="公钥配额" name="rlBPubkey" required>
            <AInputNumber
              v-model:value="formState.rlBPubkey"
              :min="1"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <div class="section-title">C 端（门户）配额</div>
        </ACol>
        <ACol :span="24">
          <AFormItem label="登录/注册/发码/找回配额" name="rlCLogin" required>
            <AInputNumber
              v-model:value="formState.rlCLogin"
              :min="1"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="图形验证码配额" name="rlCCaptcha" required>
            <AInputNumber
              v-model:value="formState.rlCCaptcha"
              :min="1"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="公钥配额" name="rlCPubkey" required>
            <AInputNumber
              v-model:value="formState.rlCPubkey"
              :min="1"
              :max="10000"
              :precision="0"
              class="field-control"
              addon-after="次"
            />
          </AFormItem>
        </ACol>
      </ARow>
    </div>
  </AForm>
</template>

<style scoped>
.panel {
  max-width: 640px;
  padding: 8px 4px 16px;
}

.section-title {
  margin-bottom: 12px;
  font-size: 15px;
  font-weight: 600;
}

.field-control {
  width: 100%;
  max-width: 420px;
}

.hint {
  margin-top: 4px;
  color: var(--ant-color-text-secondary, #8c8c8c);
  font-size: 12px;
  line-height: 1.5;
}
</style>
