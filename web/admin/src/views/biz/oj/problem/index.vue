<script setup lang="ts">
/**
 * OJ 题目列表：筛选、导入、发布/同步入口。
 */
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { listCategoryOptions } from '@/api/biz/oj-category'
import {
  deleteProblem,
  importProblem,
  pageProblem,
  syncTestcase,
  updateProblem,
} from '@/api/biz/oj-problem'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'OjProblem' })

const router = useRouter()
const categoryOptions = ref<{ label: string; value: string }[]>([])

const difficultyOptions = [
  { label: '入门', value: '1' },
  { label: '普及', value: '2' },
  { label: '提高', value: '3' },
  { label: '省选', value: '4' },
  { label: 'NOI', value: '5' },
]
const difficultyLabel: Record<string, string> = {
  '1': '入门',
  '2': '普及',
  '3': '提高',
  '4': '省选',
  '5': 'NOI',
}
const statusOptions = [
  { label: '草稿', value: '0' },
  { label: '已发布', value: '1' },
  { label: '下线', value: '2' },
]
const statusLabel: Record<string, string> = {
  '0': '草稿',
  '1': '已发布',
  '2': '下线',
}
const statusColor: Record<string, string> = {
  '0': 'default',
  '1': 'green',
  '2': 'orange',
}
const visibilityOptions = [
  { label: '公开', value: '0' },
  { label: '私有', value: '1' },
]
const visibilityLabel: Record<string, string> = {
  '0': '公开',
  '1': '私有',
}

const defaultQuery = {
  title: '',
  problem_key: '',
  difficulty: undefined as string | undefined,
  status: undefined as string | undefined,
  visibility: undefined as string | undefined,
  category_id: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const selectedKeys = ref<string[]>([])

const columns = withEllipsisColumns([
  { title: '题号', dataIndex: 'problem_key', width: 120 },
  { title: '标题', dataIndex: 'title', width: 220 },
  { title: '分类', dataIndex: 'category_name', width: 120 },
  { title: '难度', dataIndex: 'difficulty', width: 90 },
  { title: '时限(ms)', dataIndex: 'time_limit_ms', width: 100 },
  { title: '内存(MB)', dataIndex: 'memory_limit_mb', width: 100 },
  { title: '测例', dataIndex: 'testcase_count', width: 80 },
  { title: '状态', dataIndex: 'status', width: 90 },
  { title: '可见性', dataIndex: 'visibility', width: 90 },
  { title: '更新时间', dataIndex: 'updated_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 180, fixed: 'right' as const },
])

const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedKeys.value = keys.map(String)
  },
}))

async function loadCategoryOptions() {
  try {
    const resp = await listCategoryOptions()
    categoryOptions.value = (resp.items || []).map((c: any) => ({
      label: c.name,
      value: String(c.id),
    }))
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载分类失败')
    categoryOptions.value = []
  }
}

async function loadData() {
  tableLoading.value = true
  try {
    const resp = await pageProblem({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      title: queryForm.title || undefined,
      problem_key: queryForm.problem_key || undefined,
      difficulty: queryForm.difficulty,
      status: queryForm.status,
      visibility: queryForm.visibility,
      category_id: queryForm.category_id,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
    selectedKeys.value = []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题目失败')
  } finally {
    tableLoading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  loadData()
}

function onReset() {
  Object.assign(queryForm, defaultQuery)
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function goCreate() {
  router.push({ path: '/oj/problem/edit' })
}

function goEdit(record: any) {
  router.push({ path: '/oj/problem/edit', query: { id: record.id } })
}

function goTestcase(record: any) {
  router.push({ path: '/oj/problem/testcase', query: { problem_id: record.id } })
}

async function setStatus(record: any, status: string) {
  try {
    await updateProblem({ id: record.id, status })
    message.success(status === '1' ? '已发布' : '已下线')
    await loadData()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '更新状态失败')
  }
}

async function onSync(record: any) {
  try {
    await syncTestcase(record.id)
    message.success('同步完成')
    await loadData()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '同步失败')
  }
}

function confirmDelete(ids: string[]) {
  if (!ids.length) {
    message.warning('请先选择题目')
    return
  }
  Modal.confirm({
    title: '确认删除',
    content: `确定删除选中的 ${ids.length} 道题目？`,
    okType: 'danger',
    async onOk() {
      try {
        await deleteProblem(ids)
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

const importOpen = ref(false)
const importFormat = ref('auto')
const importFile = ref<File | null>(null)
const importLoading = ref(false)

function beforeImportUpload(file: File) {
  importFile.value = file
  return false
}

async function submitImport() {
  if (!importFile.value) {
    message.warning('请选择文件')
    return
  }
  importLoading.value = true
  try {
    const resp = await importProblem(importFile.value, importFormat.value)
    message.success(resp.message || `成功 ${resp.success_count || 0}，失败 ${resp.fail_count || 0}`)
    importOpen.value = false
    importFile.value = null
    await loadData()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '导入失败')
  } finally {
    importLoading.value = false
  }
}

function moreMenu(record: any) {
  const items: { key: string; label: string; danger?: boolean }[] = []
  if (record.status !== '1') items.push({ key: 'publish', label: '发布' })
  else items.push({ key: 'offline', label: '下线' })
  items.push({ key: 'sync', label: '同步沙箱' })
  items.push({ key: 'delete', label: '删除', danger: true })
  return {
    items,
    onClick: ({ key }: { key: string | number }) => {
      const k = String(key)
      if (k === 'publish') setStatus(record, '1')
      else if (k === 'offline') setStatus(record, '2')
      else if (k === 'sync') onSync(record)
      else if (k === 'delete') confirmDelete([record.id])
    },
  }
}

loadCategoryOptions()
usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="题号">
        <AInput
          v-model:value="queryForm.problem_key"
          placeholder="题号"
          allow-clear
          style="width: 140px"
        />
      </AFormItem>
      <AFormItem label="标题">
        <AInput
          v-model:value="queryForm.title"
          placeholder="标题"
          allow-clear
          style="width: 180px"
        />
      </AFormItem>
      <AFormItem label="分类">
        <ASelect
          v-model:value="queryForm.category_id"
          placeholder="请选择"
          allow-clear
          style="width: 140px"
          :options="categoryOptions"
        />
      </AFormItem>
      <AFormItem label="难度">
        <ASelect
          v-model:value="queryForm.difficulty"
          placeholder="请选择"
          allow-clear
          style="width: 120px"
          :options="difficultyOptions"
        />
      </AFormItem>
      <AFormItem label="状态">
        <ASelect
          v-model:value="queryForm.status"
          placeholder="请选择"
          allow-clear
          style="width: 120px"
          :options="statusOptions"
        />
      </AFormItem>
      <AFormItem label="可见性">
        <ASelect
          v-model:value="queryForm.visibility"
          placeholder="请选择"
          allow-clear
          style="width: 120px"
          :options="visibilityOptions"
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
        <AButton v-privilege="'oj:problem:create'" type="primary" @click="goCreate">新建</AButton>
        <AButton v-privilege="'oj:problem:import'" @click="importOpen = true">导入</AButton>
        <AButton
          v-privilege="'oj:problem:delete'"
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
        <template v-else-if="column.dataIndex === 'category_name'">
          {{ record.category_name || '未分类' }}
        </template>
        <template v-else-if="column.dataIndex === 'difficulty'">
          <ATag>{{ difficultyLabel[record.difficulty] || record.difficulty || '-' }}</ATag>
        </template>
        <template v-else-if="column.dataIndex === 'status'">
          <ATag :color="statusColor[record.status] || 'default'">
            {{ statusLabel[record.status] || record.status }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'visibility'">
          <ATag :color="record.visibility === '1' ? 'orange' : 'blue'">
            {{ visibilityLabel[record.visibility] || '公开' }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-privilege="'oj:problem:update'"
            type="link"
            size="small"
            @click="goEdit(record)"
          >
            编辑
          </AButton>
          <AButton
            v-privilege="'oj:testcase:page'"
            type="link"
            size="small"
            @click="goTestcase(record)"
          >
            测例
          </AButton>
          <ADropdown :trigger="['click']" :menu="moreMenu(record)">
            <AButton type="link" size="small">更多</AButton>
          </ADropdown>
        </template>
      </template>
    </PageTable>

    <AModal
      v-model:open="importOpen"
      title="导入题目（FPS / Hydro）"
      :confirm-loading="importLoading"
      destroy-on-hidden
      @ok="submitImport"
    >
      <AForm layout="vertical">
        <AFormItem label="格式">
          <ASelect
            v-model:value="importFormat"
            :options="[
              { label: '自动识别', value: 'auto' },
              { label: 'FPS', value: 'fps' },
              { label: 'Hydro', value: 'hydro' },
            ]"
            placeholder="请选择导入格式"
          />
        </AFormItem>
        <AFormItem label="文件">
          <AUpload
            :before-upload="beforeImportUpload"
            :max-count="1"
            accept=".xml,.zip"
            :file-list="importFile ? [{ uid: '-1', name: importFile.name, status: 'done' }] : []"
            @remove="
              () => {
                importFile = null
              }
            "
          >
            <AButton>选择 XML / ZIP</AButton>
          </AUpload>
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
