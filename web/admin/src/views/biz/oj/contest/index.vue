<script setup lang="ts">
/**
 * 竞赛管理列表：筛选分页、新建/批量删除、发布/结束，进入编辑页组题。
 */
import { message, Modal } from 'antdv-next'
import dayjs from 'dayjs'
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import {
  createContest,
  deleteContest,
  endContest,
  pageContest,
  publishContest,
} from '@/api/biz/oj-contest'

const DATETIME_FMT = 'YYYY-MM-DD HH:mm:ss'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { withEllipsisColumns } from '@/lib/table'

defineOptions({ name: 'OjContest' })

const router = useRouter()
const defaultQuery = {
  title: '',
  mode: undefined as string | undefined,
  status: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const selectedKeys = ref<string[]>([])

const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedKeys.value = keys.map(String)
  },
}))

const phaseText: Record<string, string> = {
  draft: '草稿',
  upcoming: '未开始',
  running: '进行中',
  ended: '已结束',
}
const phaseColor: Record<string, string> = {
  draft: 'default',
  upcoming: 'blue',
  running: 'green',
  ended: 'default',
}
const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', ioi: 'IOI', homework: '作业' }
const modeOptions = [
  { label: 'ACM', value: 'acm' },
  { label: 'OI', value: 'oi' },
  { label: 'IOI', value: 'ioi' },
  { label: '作业', value: 'homework' },
]
const statusOptions = [
  { label: '草稿', value: '0' },
  { label: '已发布', value: '1' },
  { label: '已结束', value: '2' },
]

const columns = withEllipsisColumns([
  { title: '标题', dataIndex: 'title', width: 220 },
  { title: '模式', dataIndex: 'mode', width: 90 },
  { title: '阶段', dataIndex: 'phase', width: 100 },
  { title: '起止', dataIndex: 'time_range', width: 280 },
  { title: '题数', dataIndex: 'problem_count', width: 70 },
  { title: '报名', dataIndex: 'register_count', width: 70 },
  { title: '操作', dataIndex: 'action', width: 220, fixed: 'right' as const },
])

async function loadData() {
  tableLoading.value = true
  try {
    const resp = await pageContest({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      title: queryForm.title || undefined,
      mode: queryForm.mode || undefined,
      status: queryForm.status || undefined,
    })
    tableData.value = (resp.items ?? []).map((it: any) => ({
      ...it,
      time_range: `${it.start_at || ''} ~ ${it.end_at || ''}`,
    }))
    total.value = Number(resp.total || 0)
    selectedKeys.value = []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载竞赛失败')
  } finally {
    tableLoading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  loadData()
}

function onReset() {
  Object.assign(queryForm, { ...defaultQuery })
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

const modalOpen = ref(false)
const modalSubmitting = ref(false)
const formRef = ref()
const formState = reactive({
  title: '',
  mode: 'acm',
  description: '',
  start_at: '',
  end_at: '',
  visibility: '0',
  register_type: '0',
  register_password: '',
  freeze_minutes: '60',
  penalty_minutes: '20',
  oi_score_policy: 'last',
})

const visibilityOptions = [
  { label: '公开', value: '0' },
  { label: '私有', value: '1' },
]

function openCreate() {
  const start = dayjs().add(1, 'day').hour(9).minute(0).second(0)
  const end = start.add(5, 'hour')
  Object.assign(formState, {
    title: '',
    mode: 'acm',
    description: '',
    start_at: start.format(DATETIME_FMT),
    end_at: end.format(DATETIME_FMT),
    visibility: '0',
    register_type: '0',
    register_password: '',
    freeze_minutes: '60',
    penalty_minutes: '20',
    oi_score_policy: 'last',
  })
  modalOpen.value = true
}

async function submitCreate() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  modalSubmitting.value = true
  try {
    const resp = await createContest({ ...formState })
    message.success('创建成功')
    modalOpen.value = false
    router.push({ path: '/oj/contest/edit', query: { id: resp.id } })
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '创建失败')
  } finally {
    modalSubmitting.value = false
  }
}

function goEdit(record: any) {
  router.push({ path: '/oj/contest/edit', query: { id: record.id } })
}

function onPublish(record: any) {
  Modal.confirm({
    title: '发布竞赛',
    content: `确认发布「${record.title}」？发布前请确认已组题。`,
    onOk: async () => {
      try {
        await publishContest(record.id)
        message.success('已发布')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '发布失败')
        throw e
      }
    },
  })
}

function onEnd(record: any) {
  Modal.confirm({
    title: '结束竞赛',
    content: `确认结束「${record.title}」？结束后解封榜。`,
    onOk: async () => {
      try {
        await endContest(record.id)
        message.success('已结束')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '操作失败')
        throw e
      }
    },
  })
}

function confirmDelete(ids: string[]) {
  if (!ids.length) {
    message.warning('请先选择竞赛')
    return
  }
  Modal.confirm({
    title: '确认删除',
    content: `确定删除选中的 ${ids.length} 个竞赛？将同时清除组题与报名，提交记录仅解除竞赛关联。`,
    okType: 'danger',
    async onOk() {
      try {
        await deleteContest(ids)
        message.success('删除成功')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '删除失败')
        throw e
      }
    },
  })
}

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="标题">
        <AInput
          v-model:value="queryForm.title"
          placeholder="请输入标题关键词"
          allow-clear
          style="width: 180px"
        />
      </AFormItem>
      <AFormItem label="模式">
        <ASelect
          v-model:value="queryForm.mode"
          allow-clear
          placeholder="请选择赛制"
          :options="modeOptions"
          style="width: 140px"
        />
      </AFormItem>
      <AFormItem label="状态">
        <ASelect
          v-model:value="queryForm.status"
          allow-clear
          placeholder="请选择状态"
          :options="statusOptions"
          style="width: 140px"
        />
      </AFormItem>
    </PageSearch>

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading"
      :row-selection="rowSelection"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton v-privilege="'oj:contest:create'" type="primary" @click="openCreate">
          新建竞赛
        </AButton>
        <AButton
          v-privilege="'oj:contest:delete'"
          danger
          :disabled="!selectedKeys.length"
          @click="confirmDelete(selectedKeys)"
        >
          批量删除
        </AButton>
      </template>
      <template #toolbarRight>
        <AButton type="text" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'title'">
          <EllipsisText :text="record.title" />
        </template>
        <template v-else-if="column.dataIndex === 'mode'">
          {{ modeText[record.mode] || record.mode }}
        </template>
        <template v-else-if="column.dataIndex === 'phase'">
          <ATag :color="phaseColor[record.phase] || 'default'">
            {{ phaseText[record.phase] || record.phase }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'time_range'">
          <EllipsisText :text="record.time_range" />
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-privilege="'oj:contest:detail'"
            type="link"
            size="small"
            @click="goEdit(record)"
          >
            管理
          </AButton>
          <AButton
            v-if="record.status === '0' || (record.status === '1' && record.phase === 'upcoming')"
            v-privilege="'oj:contest:publish'"
            type="link"
            size="small"
            @click="onPublish(record)"
          >
            发布
          </AButton>
          <AButton
            v-if="record.status === '1' && record.phase !== 'ended'"
            v-privilege="'oj:contest:end'"
            type="link"
            size="small"
            danger
            @click="onEnd(record)"
          >
            结束
          </AButton>
          <AButton
            v-privilege="'oj:contest:delete'"
            type="link"
            size="small"
            danger
            @click="confirmDelete([record.id])"
          >
            删除
          </AButton>
        </template>
      </template>
    </PageTable>

    <AModal
      v-model:open="modalOpen"
      title="新建竞赛"
      :confirm-loading="modalSubmitting"
      destroy-on-hidden
      @ok="submitCreate"
    >
      <AForm ref="formRef" :model="formState" layout="vertical">
        <AFormItem label="标题" name="title" :rules="[{ required: true, message: '请输入标题' }]">
          <AInput
            v-model:value="formState.title"
            placeholder="请输入竞赛标题"
            :maxlength="128"
            show-count
            allow-clear
          />
        </AFormItem>
        <AFormItem label="模式" name="mode">
          <ASelect
            v-model:value="formState.mode"
            placeholder="请选择赛制"
            :options="modeOptions"
          />
        </AFormItem>
        <AFormItem
          label="开始时间"
          name="start_at"
          :rules="[{ required: true, message: '请选择开始时间' }]"
        >
          <ADatePicker
            v-model:value="formState.start_at"
            show-time
            :format="DATETIME_FMT"
            :value-format="DATETIME_FMT"
            style="width: 100%"
            placeholder="请选择开始时间"
          />
        </AFormItem>
        <AFormItem
          label="结束时间"
          name="end_at"
          :rules="[{ required: true, message: '请选择结束时间' }]"
        >
          <ADatePicker
            v-model:value="formState.end_at"
            show-time
            :format="DATETIME_FMT"
            :value-format="DATETIME_FMT"
            style="width: 100%"
            placeholder="请选择结束时间"
          />
        </AFormItem>
        <AFormItem label="可见性" name="visibility">
          <ASelect
            v-model:value="formState.visibility"
            placeholder="请选择可见性"
            :options="visibilityOptions"
          />
        </AFormItem>
        <AFormItem label="简介" name="description">
          <ATextarea
            v-model:value="formState.description"
            placeholder="请输入竞赛简介 / 规则说明"
            :rows="3"
            allow-clear
          />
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
  gap: 10px;
}
</style>
