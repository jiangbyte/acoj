<script setup lang="ts">
/**
 * 按题目管理测例：文本/文件/zip 上传、详情编辑、同步沙箱。
 */
import { message, Modal } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  deleteTestcase,
  getProblemDetail,
  getTestcaseDetail,
  pageTestcase,
  syncTestcase,
  updateTestcase,
  uploadTestcase,
  uploadTestcaseZip,
} from '@/api/biz/oj-problem'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'OjProblemTestcase' })

const route = useRoute()
const router = useRouter()
const problemId = computed(() => String(route.query.problem_id || ''))

const problemTitle = ref('')
const syncedAt = ref('')
const syncVersion = ref('')

const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)

const columns = withEllipsisColumns([
  { title: 'Case Key', dataIndex: 'case_key', width: 100 },
  { title: '排序', dataIndex: 'sort', width: 70 },
  { title: '分数', dataIndex: 'score', width: 70 },
  { title: '输入大小', dataIndex: 'input_size', width: 100 },
  { title: '输出大小', dataIndex: 'output_size', width: 100 },
  { title: '输入 SHA', dataIndex: 'input_sha256', width: 140 },
  { title: '启用', dataIndex: 'enabled', width: 80 },
  { title: '更新时间', dataIndex: 'updated_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 140, fixed: 'right' as const },
])

async function loadProblem() {
  if (!problemId.value) return
  try {
    const data = await getProblemDetail(problemId.value)
    problemTitle.value = `${data.problem_key || ''} ${data.title || ''}`.trim()
    syncedAt.value = data.synced_at || ''
    syncVersion.value = data.sync_version || ''
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题目失败')
  }
}

async function loadData() {
  if (!problemId.value) return
  tableLoading.value = true
  try {
    const resp = await pageTestcase({
      problem_id: problemId.value,
      page: String(pageNum.value),
      page_size: String(pageSize.value),
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载测例失败')
  } finally {
    tableLoading.value = false
  }
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

const modalOpen = ref(false)
const modalLoading = ref(false)
const editingId = ref('')
const modalTitle = computed(() => (editingId.value ? '编辑测例' : '上传测例对'))
const form = reactive({
  case_key: '',
  sort: '',
  score: '10',
  enabled: '1',
  input: '',
  output: '',
})

/** 从本地文件名推断 case_key（如 3.in → 3）。 */
function stemFromName(name: string) {
  const base = name.split(/[/\\]/).pop() || ''
  return base.replace(/\.(in|out)$/i, '')
}

function readFileAsText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(new Error('读取文件失败'))
    reader.readAsText(file)
  })
}

async function onPickIn(ev: Event) {
  const file = (ev.target as HTMLInputElement).files?.[0]
  if (!file) return
  form.input = await readFileAsText(file)
  if (!form.case_key) form.case_key = stemFromName(file.name)
}

async function onPickOut(ev: Event) {
  const file = (ev.target as HTMLInputElement).files?.[0]
  if (!file) return
  form.output = await readFileAsText(file)
  if (!form.case_key) form.case_key = stemFromName(file.name)
}

function openUpload() {
  editingId.value = ''
  Object.assign(form, {
    case_key: '',
    sort: '',
    score: '10',
    enabled: '1',
    input: '',
    output: '',
  })
  modalOpen.value = true
}

async function openEdit(id: string) {
  modalLoading.value = true
  editingId.value = id
  try {
    const data = await getTestcaseDetail(id)
    Object.assign(form, {
      case_key: data.case_key || '',
      sort: data.sort || '',
      score: data.score || '10',
      enabled: data.enabled || '1',
      input: data.input || '',
      output: data.output || '',
    })
    if (data.truncated === '1') {
      message.warning('内容过大已截断，保存将覆盖为当前可见内容')
    }
    modalOpen.value = true
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载测例失败')
    editingId.value = ''
  } finally {
    modalLoading.value = false
  }
}

async function submitModal() {
  if (!form.input || !form.output) {
    message.warning('请填写输入与输出')
    return
  }
  modalLoading.value = true
  try {
    if (editingId.value) {
      await updateTestcase({
        id: editingId.value,
        case_key: form.case_key || undefined,
        sort: form.sort || undefined,
        score: form.score || undefined,
        enabled: form.enabled || undefined,
        input: form.input,
        output: form.output,
      })
      message.success('已更新')
    } else {
      await uploadTestcase({
        problem_id: problemId.value,
        case_key: form.case_key || undefined,
        sort: form.sort || undefined,
        score: form.score || undefined,
        input: form.input,
        output: form.output,
      })
      message.success('上传成功')
    }
    modalOpen.value = false
    await loadData()
    await loadProblem()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    modalLoading.value = false
  }
}

const zipInputRef = ref<HTMLInputElement | null>(null)
const zipLoading = ref(false)

function triggerZip() {
  zipInputRef.value?.click()
}

async function onZipChange(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  zipLoading.value = true
  try {
    const resp = await uploadTestcaseZip(problemId.value, file)
    message.success(resp.message || '导入完成')
    await loadData()
    await loadProblem()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || 'zip 导入失败')
  } finally {
    zipLoading.value = false
  }
}

function confirmDelete(id: string) {
  Modal.confirm({
    title: '确认删除',
    content: '删除后需重新同步沙箱目录',
    okType: 'danger',
    async onOk() {
      try {
        await deleteTestcase(id)
        message.success('已删除')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '删除失败')
        throw e
      }
    },
  })
}

const syncing = ref(false)
async function onSync() {
  syncing.value = true
  try {
    await syncTestcase(problemId.value)
    message.success('已同步到沙箱目录')
    await loadProblem()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '同步失败')
  } finally {
    syncing.value = false
  }
}

onMounted(async () => {
  if (!problemId.value) {
    message.warning('缺少 problem_id')
    router.replace('/oj/problem')
    return
  }
  await loadProblem()
  await loadData()
})
</script>

<template>
  <div class="page">
    <AAlert
      :type="syncedAt ? 'success' : 'warning'"
      show-icon
      :message="
        syncedAt
          ? `${problemTitle || problemId} · 已同步：${syncedAt}（version ${syncVersion || '-'}）`
          : `${problemTitle || problemId} · 尚未同步到沙箱，判题前请先同步`
      "
    />

    <input
      ref="zipInputRef"
      type="file"
      accept=".zip,application/zip"
      class="hidden-input"
      @change="onZipChange"
    />

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton v-privilege="'oj:testcase:upload'" type="primary" @click="openUpload">
          上传测例
        </AButton>
        <AButton v-privilege="'oj:testcase:upload'" :loading="zipLoading" @click="triggerZip">
          导入 Zip
        </AButton>
        <AButton v-privilege="'oj:testcase:sync'" :loading="syncing" @click="onSync">
          同步沙箱
        </AButton>
        <AButton @click="router.push({ path: '/oj/problem/edit', query: { id: problemId } })">
          返回编辑
        </AButton>
        <AButton
          @click="router.push({ path: '/oj/problem/debug', query: { problem_id: problemId } })"
        >
          调试自测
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
        <template v-if="column.dataIndex === 'input_sha256'">
          <EllipsisText :text="(record.input_sha256 || '').slice(0, 12)" />
        </template>
        <template v-else-if="column.dataIndex === 'enabled'">
          <ATag :color="record.enabled === '1' || record.enabled === 1 ? 'green' : 'default'">
            {{ record.enabled === '1' || record.enabled === 1 ? '启用' : '禁用' }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-privilege="'oj:testcase:page'"
            type="link"
            size="small"
            @click="openEdit(record.id)"
          >
            编辑
          </AButton>
          <AButton
            v-privilege="'oj:testcase:delete'"
            type="link"
            size="small"
            danger
            @click="confirmDelete(record.id)"
          >
            删除
          </AButton>
        </template>
      </template>
    </PageTable>

    <AModal
      v-model:open="modalOpen"
      :title="modalTitle"
      :confirm-loading="modalLoading"
      destroy-on-hidden
      width="720px"
      @ok="submitModal"
    >
      <AForm layout="vertical">
        <ARow :gutter="16">
          <ACol :span="8">
            <AFormItem label="Case Key（可选）">
              <AInput v-model:value="form.case_key" placeholder="空则自动编号" />
            </AFormItem>
          </ACol>
          <ACol :span="8">
            <AFormItem label="排序">
              <AInput v-model:value="form.sort" placeholder="请输入排序" />
            </AFormItem>
          </ACol>
          <ACol :span="8">
            <AFormItem label="分数">
              <AInput v-model:value="form.score" placeholder="请输入分值" />
            </AFormItem>
          </ACol>
        </ARow>
        <AFormItem v-if="editingId" label="启用">
          <ASelect
            v-model:value="form.enabled"
            :options="[
              { label: '启用', value: '1' },
              { label: '禁用', value: '0' },
            ]"
            placeholder="请选择状态"
          />
        </AFormItem>
        <AFormItem label="选择 .in 文件（可选）">
          <input type="file" accept=".in,text/plain" @change="onPickIn" />
        </AFormItem>
        <AFormItem label="选择 .out 文件（可选）">
          <input type="file" accept=".out,text/plain" @change="onPickOut" />
        </AFormItem>
        <ARow :gutter="16">
          <ACol :xs="24" :md="12">
            <AFormItem label="输入 (.in)" required>
              <ATextarea
                v-model:value="form.input"
                :rows="10"
                class="mono"
                placeholder="请输入输入数据"
              />
            </AFormItem>
          </ACol>
          <ACol :xs="24" :md="12">
            <AFormItem label="输出 (.out)" required>
              <ATextarea
                v-model:value="form.output"
                :rows="10"
                class="mono"
                placeholder="请输入输出数据"
              />
            </AFormItem>
          </ACol>
        </ARow>
      </AForm>
    </AModal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  gap: 10px;
}
.mono :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
.hidden-input {
  display: none;
}
</style>
