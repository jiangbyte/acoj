<script setup lang="ts">
/**
 * 个人中心-基本资料：展示账号信息，昵称可编辑保存（复用 profile/me 接口）。
 * 暂无组织/手机/邮箱/头像上传接口，字段用 UI 占位展示。
 */
import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'

import { fetchMe } from '@/api/profile'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

const loading = ref(false)
const saving = ref(false)
const formRef = ref()

const formState = reactive({
  username: '',
  nickname: '',
  status: '',
  createdAt: '',
  updatedAt: '',
})

const avatarText = computed(() => (formState.nickname || formState.username || '用').slice(0, 1))

/**
 * 加载我的资料并回填表单。
 */
async function loadData() {
  loading.value = true
  try {
    // 1. 拉取我的详情
    const detail = await fetchMe()
    // 2. 回填表单；暂无组织/状态接口，用占位值
    formState.username = detail?.username || userStore.userInfo?.username || ''
    formState.nickname = detail?.nickname || userStore.userInfo?.nickname || ''
    formState.status = detail?.status || '正常'
    formState.createdAt = detail?.created_at || '-'
    formState.updatedAt = detail?.updated_at || '-'
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载个人信息失败')
    // 3. 失败时用本地会话兜底
    formState.username = userStore.userInfo?.username || ''
    formState.nickname = userStore.userInfo?.nickname || ''
    formState.status = '正常'
    formState.createdAt = '-'
    formState.updatedAt = '-'
  } finally {
    loading.value = false
  }
}

/**
 * 保存昵称（更新接口未接入时仅做占位提示）。
 */
async function onSave() {
  await formRef.value?.validate()
  saving.value = true
  try {
    // 1. 更新接口暂未接入，先占位提示
    message.info('昵称保存接口暂未接入，当前为占位演示')
    // 2. 同步本地展示
    if (userStore.userInfo) userStore.userInfo.nickname = formState.nickname.trim()
  } finally {
    saving.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <ACard size="small" :bordered="false" class="panel-card" title="基本资料">
    <ASpin :spinning="loading">
      <div class="panel-scroll">
        <div class="profile-body">
          <AForm
            ref="formRef"
            :model="formState"
            :label-col="{ style: { width: '90px' } }"
            class="profile-form"
          >
            <AFormItem label="登录账号">
              <AInput v-model:value="formState.username" disabled />
            </AFormItem>
            <AFormItem
              label="昵称"
              name="nickname"
              :rules="[{ required: true, message: '请输入昵称' }]"
            >
              <AInput
                v-model:value="formState.nickname"
                placeholder="请输入昵称"
                :maxlength="32"
                allow-clear
              />
            </AFormItem>
            <AFormItem label="状态">
              <AInput v-model:value="formState.status" disabled />
            </AFormItem>
            <AFormItem label="注册时间">
              <AInput v-model:value="formState.createdAt" disabled />
            </AFormItem>
            <AFormItem label="最近更新">
              <AInput v-model:value="formState.updatedAt" disabled />
            </AFormItem>
            <AFormItem :wrapper-col="{ offset: 0 }" class="form-actions">
              <AButton type="primary" :loading="saving" @click="onSave">保存</AButton>
            </AFormItem>
          </AForm>

          <div class="profile-avatar">
            <AAvatar :size="88" style="background: #1677ff; font-size: 32px">
              {{ avatarText }}
            </AAvatar>
            <div class="avatar-tip">头像暂不支持上传</div>
          </div>
        </div>
      </div>
    </ASpin>
  </ACard>
</template>

<style scoped lang="less">
.panel-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;

  :deep(.ant-card-body) {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    padding: 12px;
  }
}

/* 内容超出时仅本区域滚动，侧边栏保持不动 */
.panel-scroll {
  flex: 1;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
}

.profile-body {
  display: flex;
  gap: 32px;
  align-items: flex-start;
}

.profile-form {
  flex: 1;
  max-width: 460px;
}

.form-actions {
  margin-bottom: 0;
}

.profile-avatar {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding-top: 8px;
}

.avatar-tip {
  font-size: 12px;
  color: #aaa;
}

@media (max-width: 640px) {
  .profile-body {
    flex-direction: column-reverse;
    align-items: stretch;
    gap: 16px;
  }

  .profile-avatar {
    align-items: center;
    padding-top: 0;
  }

  .profile-form {
    max-width: none;
  }
}
</style>
