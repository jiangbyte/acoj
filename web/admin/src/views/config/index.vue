<script setup lang="ts">
/**
 * 系统配置：邮件 / 存储 / 登录 / 密码 / 验证码 / OTP / 审计 / 限流各有独立页签；其他配置仅作最后兜底。
 */
import { message } from 'antdv-next'
import { computed, reactive, ref, watch } from 'vue'

import { pageConfig, updateConfig } from '@/api/system/config'
import { notifyPublicConfigChanged } from '@/composables/use-public-policy'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { withEllipsisColumns } from '@/lib/ui/table'

import MailPanel from './panels/mail-panel.vue'
import SecurityPanel from './panels/security-panel.vue'
import StoragePanel from './panels/storage-panel.vue'

defineOptions({ name: 'SystemConfig' })

const activeTab = ref('mail')
const mailRef = ref()
const storageRef = ref()
const loginRef = ref()
const passwordRef = ref()
const captchaRef = ref()
const otpRef = ref()
const auditRef = ref()
const ratelimitRef = ref()
const pageLoading = ref(false)
const pageSubmitting = ref(false)

const defaultQuery = {
  config_key: '',
  status: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })
const paging = reactive({
  current: 1,
  size: 10,
  total: 0,
})
const tableData = ref<any[]>([])
const tableLoading = ref(false)

const columns = withEllipsisColumns([
  { title: '分组', dataIndex: 'group_name', width: 120 },
  { title: '配置键', dataIndex: 'config_key', width: 240 },
  { title: '配置值', dataIndex: 'config_value', width: 180 },
  { title: '类型', dataIndex: 'value_type', width: 90 },
  { title: '备注', dataIndex: 'remark', width: 220 },
  { title: '状态', dataIndex: 'status', width: 90 },
  { title: '更新时间', dataIndex: 'updated_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 100, fixed: 'right' as const },
])

const editOpen = ref(false)
const editSubmitting = ref(false)
const editFormRef = ref()
const editForm = reactive({
  config_key: '',
  config_value: '',
  remark: '',
  value_type: '',
})

const formTabs = ['mail', 'storage', 'login', 'password', 'captcha', 'otp', 'audit', 'ratelimit']
const securityTabs = ['login', 'password', 'captcha', 'otp', 'audit', 'ratelimit']
const savePrivilege = computed(() =>
  securityTabs.includes(activeTab.value) ? 'system:security_config:update' : 'system:config:update',
)

function panelRef() {
  switch (activeTab.value) {
    case 'mail':
      return mailRef.value
    case 'storage':
      return storageRef.value
    case 'login':
      return loginRef.value
    case 'password':
      return passwordRef.value
    case 'captcha':
      return captchaRef.value
    case 'otp':
      return otpRef.value
    case 'audit':
      return auditRef.value
    case 'ratelimit':
      return ratelimitRef.value
    default:
      return null
  }
}

/** 拉取未纳入专属页签的其它配置。后端无 group_name 时排除已托管分组。 */
async function loadOther() {
  tableLoading.value = true
  try {
    const resp = await pageConfig({
      current: paging.current,
      size: paging.size,
      config_key: queryForm.config_key || undefined,
      status: queryForm.status,
    })
    tableData.value = resp.records ?? []
    paging.total = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载配置失败')
  } finally {
    tableLoading.value = false
  }
}

function onSearch() {
  paging.current = 1
  loadOther()
}

function onReset() {
  Object.assign(queryForm, defaultQuery)
  onSearch()
}

function onPageChange(current: number, size: number) {
  paging.current = current
  paging.size = size
  loadOther()
}

function openEdit(record: any) {
  Object.assign(editForm, {
    config_key: record.config_key,
    config_value: record.config_value,
    remark: record.remark || '',
    value_type: record.value_type || '',
  })
  editOpen.value = true
}

async function submitEdit() {
  try {
    await editFormRef.value?.validate()
  } catch {
    return
  }
  editSubmitting.value = true
  try {
    await updateConfig([{ config_key: editForm.config_key, config_value: editForm.config_value }])
    notifyPublicConfigChanged()
    message.success('更新成功')
    editOpen.value = false
    await loadOther()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '更新失败')
  } finally {
    editSubmitting.value = false
  }
}

/** 按当前页签刷新：表单页签走各自 load，其它走列表。 */
async function onRefresh() {
  pageLoading.value = true
  try {
    if (activeTab.value === 'other') {
      await loadOther()
      return
    }
    await panelRef()?.load()
  } finally {
    pageLoading.value = false
  }
}

/** 保存当前表单页签。 */
async function onSave() {
  pageSubmitting.value = true
  try {
    await panelRef()?.save()
  } finally {
    pageSubmitting.value = false
  }
}

watch(activeTab, () => {
  void onRefresh()
})

usePageReload(onRefresh)
</script>

<template>
  <div class="page">
    <ASpin :spinning="pageLoading" class="page-spin">
      <ACard variant="borderless" class="form-card" :bordered="false">
        <div class="sec-form">
          <div class="sec-body" :class="{ 'list-mode': activeTab === 'other' }">
            <ATabs v-model:active-key="activeTab" class="top-tabs" tab-position="top">
              <ATabPane key="mail" tab="邮件配置" force-render>
                <MailPanel ref="mailRef" />
              </ATabPane>
              <ATabPane key="storage" tab="存储配置" force-render>
                <StoragePanel ref="storageRef" />
              </ATabPane>
              <ATabPane key="login" tab="登录配置" force-render>
                <SecurityPanel ref="loginRef" section="login" />
              </ATabPane>
              <ATabPane key="password" tab="密码配置" force-render>
                <SecurityPanel ref="passwordRef" section="password" />
              </ATabPane>
              <ATabPane key="captcha" tab="验证码配置" force-render>
                <SecurityPanel ref="captchaRef" section="captcha" />
              </ATabPane>
              <ATabPane key="otp" tab="OTP配置" force-render>
                <SecurityPanel ref="otpRef" section="otp" />
              </ATabPane>
              <ATabPane key="audit" tab="审计配置" force-render>
                <SecurityPanel ref="auditRef" section="audit" />
              </ATabPane>
              <ATabPane key="ratelimit" tab="限流配置" force-render>
                <SecurityPanel ref="ratelimitRef" section="ratelimit" />
              </ATabPane>
              <ATabPane key="other" tab="其他配置">
                <div class="list-pane">
                  <PageSearch @search="onSearch" @reset="onReset">
                    <AFormItem label="配置键">
                      <AInput
                        v-model:value="queryForm.config_key"
                        placeholder="请输入配置键"
                        allow-clear
                        style="width: 220px"
                      />
                    </AFormItem>
                    <AFormItem label="状态">
                      <ASelect
                        v-model:value="queryForm.status"
                        placeholder="请选择状态"
                        allow-clear
                        style="width: 140px"
                        :options="[
                          { label: '启用', value: '1' },
                          { label: '禁用', value: '0' },
                        ]"
                      />
                    </AFormItem>
                  </PageSearch>

                  <PageTable
                    v-model:current="paging.current"
                    v-model:page-size="paging.size"
                    :total="paging.total"
                    :columns="columns"
                    :data-source="tableData"
                    :loading="tableLoading"
                    row-key="id"
                    size="small"
                    bordered
                    :scroll="{ x: 1220 }"
                    @change="onPageChange"
                  >
                    <template #toolbarRight>
                      <AButton type="text" @click="loadOther">
                        <template #icon>
                          <IconParkRefresh />
                        </template>
                      </AButton>
                    </template>
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.dataIndex === 'config_key'">
                        <EllipsisText :text="record.config_key" />
                      </template>
                      <template v-else-if="column.dataIndex === 'config_value'">
                        <EllipsisText :text="record.config_value" />
                      </template>
                      <template v-else-if="column.dataIndex === 'remark'">
                        <EllipsisText :text="record.remark" />
                      </template>
                      <template v-else-if="column.dataIndex === 'status'">
                        <ATag :color="record.status === '1' ? 'green' : 'red'">
                          {{ record.status === '1' ? '启用' : '禁用' }}
                        </ATag>
                      </template>
                      <template v-else-if="column.dataIndex === 'action'">
                        <AButton
                          v-privilege="'system:config:update'"
                          type="link"
                          size="small"
                          @click="openEdit(record)"
                        >
                          编辑
                        </AButton>
                      </template>
                    </template>
                  </PageTable>
                </div>
              </ATabPane>
            </ATabs>
          </div>

          <div v-if="formTabs.includes(activeTab)" class="sec-footer">
            <ASpace>
              <AButton
                v-privilege="savePrivilege"
                type="primary"
                :loading="pageSubmitting"
                @click="onSave"
              >
                保存
              </AButton>
              <AButton :loading="pageLoading" @click="onRefresh">刷新</AButton>
            </ASpace>
          </div>
        </div>
      </ACard>
    </ASpin>

    <AModal
      v-model:open="editOpen"
      title="编辑配置"
      :confirm-loading="editSubmitting"
      destroy-on-close
      @ok="submitEdit"
    >
      <AForm
        ref="editFormRef"
        :model="editForm"
        :label-col="{ span: 6 }"
        :wrapper-col="{ span: 16 }"
      >
        <AFormItem label="配置键">
          <AInput v-model:value="editForm.config_key" disabled />
        </AFormItem>
        <AFormItem label="类型">
          <AInput v-model:value="editForm.value_type" disabled />
        </AFormItem>
        <AFormItem
          label="配置值"
          name="config_value"
          :rules="[{ required: true, message: '请输入配置值' }]"
        >
          <AInput v-model:value="editForm.config_value" placeholder="请输入配置值" />
        </AFormItem>
        <AFormItem label="备注">
          <ATextarea v-model:value="editForm.remark" :rows="2" disabled />
        </AFormItem>
      </AForm>
    </AModal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}

.page-spin {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.page :deep(.ant-spin-nested-loading),
.page :deep(.ant-spin-container) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.form-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.form-card :deep(.ant-card-body) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  padding: 16px 20px;
}

.sec-form {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.sec-body {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.top-tabs {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

/* 顶栏页签固定，只滚动下方内容 */
.top-tabs :deep(> .ant-tabs-nav) {
  flex-shrink: 0;
  margin-bottom: 0;
}

.top-tabs :deep(> .ant-tabs-body-holder),
.top-tabs :deep(> .ant-tabs-body-holder > .ant-tabs-body) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  overflow: hidden;
}

.top-tabs :deep(> .ant-tabs-body-holder > .ant-tabs-body > .ant-tabs-content-active) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  overflow: auto;
}

.top-tabs :deep(> .ant-tabs-body-holder > .ant-tabs-body > .ant-tabs-content-hidden) {
  display: none;
}

/* 存储/安全有内层页签时，外层不再整体滚动 */
.top-tabs :deep(> .ant-tabs-body-holder > .ant-tabs-body > .ant-tabs-content-active:has(.inner-tabs)) {
  overflow: hidden;
}

.top-tabs :deep(.ant-tabs-content-active .ant-form:has(.inner-tabs)) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  height: 100%;
}

.sec-body.list-mode :deep(> .top-tabs > .ant-tabs-body-holder > .ant-tabs-body > .ant-tabs-content-active) {
  overflow: hidden;
}

.list-pane {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
  padding-top: 12px;
  overflow: hidden;
}

/* 已在页签卡片内，检索/表格不再套一层卡片外观 */
.list-pane :deep(.page-search),
.list-pane :deep(.page-table) {
  background: transparent;
  box-shadow: none;
  border-radius: 0;
}

.list-pane :deep(.page-search .ant-card-body) {
  padding: 0 0 4px;
}

.list-pane :deep(.page-table .ant-card-body) {
  padding: 0 0 8px;
}

.sec-footer {
  flex-shrink: 0;
  padding-top: 12px;
  border-top: 1px solid var(--ant-color-split, #f0f0f0);
}
</style>
