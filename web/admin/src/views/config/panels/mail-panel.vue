<script setup lang="ts">
/**
 * 系统配置-邮件通道表单：按 mail 分组回填与批量保存。
 */
import { message } from 'antdv-next'
import { reactive, ref } from 'vue'

import { pageConfig, updateConfig } from '@/api/system/config'
import { fetchAllPages } from '@/lib/ui/fetch-all-pages'

import { mailModeOptions } from '../constants'

/** 邮件配置键，与初始化 SQL / AppSender 热读键一致 */
const KEY = {
  mode: 'mail.mode',
  host: 'mail.host',
  port: 'mail.port',
  username: 'mail.username',
  password: 'mail.password',
  from: 'mail.from',
  ssl: 'mail.ssl',
} as const

const loading = ref(false)
const submitting = ref(false)
const formRef = ref()
const formState = reactive({
  mode: 'stub',
  host: '',
  port: '465',
  username: '',
  password: '',
  from: '',
  ssl: true,
})

/** 布尔配置按后端字符串还原；空值走默认。 */
function parseBool(v: string | undefined, def = false) {
  if (v == null || v === '') return def
  return v === 'true' || v === '1'
}

/** 邮件端口按整数字符串校验，提交仍走原字符串。 */
function isMailPort(raw: string) {
  const text = String(raw || '').trim()
  if (!/^\d+$/.test(text)) return false
  const n = Number(text)
  return n >= 1 && n <= 65535
}

/** 拉取邮件分组配置并填入表单。 */
async function load() {
  loading.value = true
  try {
    const items = await fetchAllPages((current, size) =>
      pageConfig({ current, size, group_name: 'mail' }),
    )
    const map: Record<string, string> = {}
    for (const it of items) {
      if (it?.config_key) map[it.config_key] = String(it.config_value ?? '')
    }
    if (!items.length) {
      message.warning('邮件配置不存在，请检查初始化数据')
    }
    formState.mode = map[KEY.mode] || 'stub'
    formState.host = map[KEY.host] || ''
    formState.port = map[KEY.port] || '465'
    formState.username = map[KEY.username] || ''
    formState.password = map[KEY.password] || ''
    formState.from = map[KEY.from] || ''
    formState.ssl = parseBool(map[KEY.ssl], true)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载邮件配置失败')
  } finally {
    loading.value = false
  }
}

/** 保存邮件配置；成功后回读最新落库值。 */
async function save() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  const mode = String(formState.mode || '').trim()
  const host = String(formState.host || '').trim()
  const from = String(formState.from || '').trim()
  const port = String(formState.port || '').trim()
  if (mode !== 'stub' && mode !== 'smtp') {
    message.error('邮件通道须为 stub 或 smtp')
    return
  }
  if (!isMailPort(port)) {
    message.error('SMTP 端口须为 1～65535 的整数')
    return
  }
  if (mode === 'smtp' && !host) {
    message.error('SMTP 通道须填写主机')
    return
  }
  if (mode === 'smtp' && !from) {
    message.error('SMTP 通道须填写发件人')
    return
  }
  const pwdRaw = String(formState.password || '').trim()
  const pwdSubmit = pwdRaw.startsWith('****') ? '' : pwdRaw
  submitting.value = true
  try {
    await updateConfig(
      [
        { config_key: KEY.mode, config_value: mode },
        { config_key: KEY.host, config_value: host },
        { config_key: KEY.port, config_value: port },
        { config_key: KEY.username, config_value: String(formState.username || '').trim() },
        { config_key: KEY.password, config_value: pwdSubmit },
        { config_key: KEY.from, config_value: from },
        { config_key: KEY.ssl, config_value: formState.ssl ? 'true' : 'false' },
      ],
      { reauth: true },
    )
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
      <div class="section-title">邮件通道</div>
      <ARow :gutter="[16, 4]">
        <ACol :span="24">
          <AFormItem label="通道模式" name="mode" required>
            <ASelect
              v-model:value="formState.mode"
              class="field-control"
              placeholder="请选择通道模式"
              :options="mailModeOptions"
            />
            <div class="hint">stub 仅记脱敏日志；smtp 走真实发信，须配齐主机与发件人</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="SMTP 主机" name="host">
            <AInput
              v-model:value="formState.host"
              class="field-control"
              placeholder="请输入 SMTP 主机"
              allow-clear
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem
            label="SMTP 端口"
            name="port"
            required
            :rules="[{ required: true, message: '请输入 SMTP 端口' }]"
          >
            <AInput
              v-model:value="formState.port"
              class="field-control"
              placeholder="请输入 SMTP 端口"
              allow-clear
            />
            <div class="hint">默认 465；SSL 关闭时走 STARTTLS</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="SMTP 用户名" name="username">
            <AInput
              v-model:value="formState.username"
              class="field-control"
              placeholder="请输入 SMTP 用户名"
              allow-clear
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="SMTP 密码" name="password">
            <AInputPassword
              v-model:value="formState.password"
              class="field-control"
              placeholder="请输入 SMTP 密码"
              autocomplete="off"
            />
            <div class="hint">留空或保持掩码表示不修改原密码</div>
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="发件人" name="from">
            <AInput
              v-model:value="formState.from"
              class="field-control"
              placeholder="请输入发件人地址"
              allow-clear
            />
          </AFormItem>
        </ACol>
        <ACol :span="24">
          <AFormItem label="启用 SSL" name="ssl">
            <ASwitch
              v-model:checked="formState.ssl"
              checked-children="开启"
              un-checked-children="关闭"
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
