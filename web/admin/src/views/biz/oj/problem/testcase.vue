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
type CaseSide = 'input' | 'output'
const inFileInputRef = ref<HTMLInputElement | null>(null)
const outFileInputRef = ref<HTMLInputElement | null>(null)
const caseFileNames = reactive<Record<CaseSide, string>>({ input: '', output: '' })
const caseFileLoading = reactive<Record<CaseSide, boolean>>({ input: false, output: false })
const draggingCaseSide = ref<CaseSide | ''>('')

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

function triggerCaseFile(side: CaseSide) {
  const input = side === 'input' ? inFileInputRef.value : outFileInputRef.value
  if (!input) return
  input.value = ''
  input.click()
}

async function applyCaseFile(side: CaseSide, file: File) {
  const expectedSuffix = side === 'input' ? '.in' : '.out'
  const oppositeSuffix = side === 'input' ? '.out' : '.in'
  const lowerName = file.name.toLowerCase()
  if (lowerName.endsWith(oppositeSuffix)) {
    message.warning(`请为${side === 'input' ? '输入' : '输出'}选择 ${expectedSuffix} 文件`)
    return
  }

  caseFileLoading[side] = true
  try {
    form[side] = await readFileAsText(file)
    caseFileNames[side] = file.name
    if (!form.case_key) form.case_key = stemFromName(file.name)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || `读取 ${file.name} 失败`)
  } finally {
    caseFileLoading[side] = false
  }
}

async function onCaseFileChange(side: CaseSide, ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  await applyCaseFile(side, file)
}

function onEditorDragEnter(side: CaseSide, ev: DragEvent) {
  ev.preventDefault()
  draggingCaseSide.value = side
}

function onEditorDragLeave(side: CaseSide, ev: DragEvent) {
  if (
    ev.relatedTarget instanceof Node &&
    (ev.currentTarget as HTMLElement).contains(ev.relatedTarget)
  ) {
    return
  }
  if (draggingCaseSide.value === side) draggingCaseSide.value = ''
}

async function onEditorDrop(side: CaseSide, ev: DragEvent) {
  ev.preventDefault()
  draggingCaseSide.value = ''
  const file = ev.dataTransfer?.files?.[0]
  if (file) await applyCaseFile(side, file)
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
  Object.assign(caseFileNames, { input: '', output: '' })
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
    Object.assign(caseFileNames, { input: '', output: '' })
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
    <input
      ref="inFileInputRef"
      type="file"
      accept=".in,.txt,text/plain"
      class="hidden-input"
      @change="onCaseFileChange('input', $event)"
    />
    <input
      ref="outFileInputRef"
      type="file"
      accept=".out,.txt,text/plain"
      class="hidden-input"
      @change="onCaseFileChange('output', $event)"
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
        <ARow :gutter="16">
          <ACol :xs="24" :md="12">
            <AFormItem label="输入 (.in)" required>
              <div
                class="case-editor"
                :class="{ 'is-dragging': draggingCaseSide === 'input' }"
                @dragenter="onEditorDragEnter('input', $event)"
                @dragover.prevent
                @dragleave="onEditorDragLeave('input', $event)"
                @drop="onEditorDrop('input', $event)"
              >
                <div class="case-editor__toolbar">
                  <span class="case-editor__hint">
                    <IconParkUpload />
                    <span>{{ caseFileNames.input || '可拖入文件，或' }}</span>
                  </span>
                  <AButton
                    type="link"
                    size="small"
                    :loading="caseFileLoading.input"
                    @click="triggerCaseFile('input')"
                  >
                    {{ caseFileNames.input ? '更换 .in 文件' : '选择 .in 文件' }}
                  </AButton>
                </div>
                <ATextarea
                  v-model:value="form.input"
                  :rows="10"
                  class="mono case-editor__textarea"
                  placeholder="请输入输入数据，或上传 .in 文件自动填入"
                />
              </div>
            </AFormItem>
          </ACol>
          <ACol :xs="24" :md="12">
            <AFormItem label="输出 (.out)" required>
              <div
                class="case-editor"
                :class="{ 'is-dragging': draggingCaseSide === 'output' }"
                @dragenter="onEditorDragEnter('output', $event)"
                @dragover.prevent
                @dragleave="onEditorDragLeave('output', $event)"
                @drop="onEditorDrop('output', $event)"
              >
                <div class="case-editor__toolbar">
                  <span class="case-editor__hint">
                    <IconParkUpload />
                    <span>{{ caseFileNames.output || '可拖入文件，或' }}</span>
                  </span>
                  <AButton
                    type="link"
                    size="small"
                    :loading="caseFileLoading.output"
                    @click="triggerCaseFile('output')"
                  >
                    {{ caseFileNames.output ? '更换 .out 文件' : '选择 .out 文件' }}
                  </AButton>
                </div>
                <ATextarea
                  v-model:value="form.output"
                  :rows="10"
                  class="mono case-editor__textarea"
                  placeholder="请输入输出数据，或上传 .out 文件自动填入"
                />
              </div>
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
.case-editor {
  overflow: hidden;
  border: 1px solid #d9d9d9;
  border-radius: 0;
  background: #fff;
  transition:
    border-color 0.2s,
    box-shadow 0.2s;
}
.case-editor.is-dragging {
  border-color: #1677ff;
  box-shadow: 0 0 0 2px rgb(22 119 255 / 15%);
}
.case-editor:focus-within {
  border-color: #1677ff;
}
.case-editor__toolbar {
  display: flex;
  min-height: 38px;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 4px 8px 4px 12px;
  border-bottom: 1px solid #f0f0f0;
  background: #fafafa;
}
.case-editor__hint {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 6px;
  color: rgb(0 0 0 / 45%);
  font-size: 12px;
}
.case-editor__hint span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.case-editor__textarea :deep(textarea) {
  border: 0;
  border-radius: 0;
  box-shadow: none;
  resize: vertical;
}
.hidden-input {
  display: none;
}
</style>
