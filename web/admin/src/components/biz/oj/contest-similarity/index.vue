<script setup lang="ts">
/**
 * 竞赛相似检测：选题一键查重 → 可疑对报告 → 双栏对比。
 */
import { CodeEditor } from '@light/shared/code-editor'
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import {
  getContestSimilarityPairDetail,
  getContestSimilarityStatus,
  pageContestSimilarityReport,
  runContestSimilarity,
} from '@/api/biz/oj-contest'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import { withEllipsisColumns } from '@/lib/table'

const props = defineProps<{
  contestId: string
  problems: { problem_id: string; label: string; problem_key?: string; problem_title?: string }[]
}>()

const problemOptions = computed(() => [
  { label: '全部题目', value: '' },
  ...props.problems.map((p) => ({
    label: `${p.label || ''} ${p.problem_key || p.problem_id}${p.problem_title ? ' · ' + p.problem_title : ''}`.trim(),
    value: String(p.problem_id),
  })),
])

const filterProblemId = ref('')
const runProblemId = ref('')
const threshold = ref('0.3')
const minSimilarity = ref('0.7')
const running = ref(false)
const statusLoading = ref(false)
const reportLoading = ref(false)
const batch = ref<any>(null)
const batches = ref<any[]>([])
const selectedBatchId = ref('')

const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const rows = ref<any[]>([])

const modalOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<any>(null)

let pollTimer: ReturnType<typeof setInterval> | null = null

const columns = withEllipsisColumns([
  { title: '题号', dataIndex: 'label', width: 72 },
  { title: '用户 A', dataIndex: 'user_a', width: 140 },
  { title: '用户 B', dataIndex: 'user_b', width: 140 },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '相似度', dataIndex: 'similarity', width: 100 },
  { title: '操作', dataIndex: 'action', width: 90, fixed: 'right' as const },
])

const progressText = computed(() => {
  const b = batch.value
  if (!b?.id) return ''
  const totalRuns = Number(b.run_total || 0)
  const done = Number(b.run_done || 0) + Number(b.run_failed || 0)
  if (b.status === 'pending' || b.status === 'running') {
    return `查重进行中 ${done}/${totalRuns} 组`
  }
  if (b.status === 'failed') return '查重失败'
  return `已完成 · 可疑对 ${b.pair_count || 0}`
})

const batchOptions = computed(() =>
  (batches.value || []).map((b: any) => ({
    label: `${b.created_at || b.id} · ${b.status}${b.problem_id && b.problem_id !== '0' ? ' · 单题' : ' · 全赛'}`,
    value: String(b.id),
  })),
)

const editorLang = computed(() => {
  const lang = String(detail.value?.language || 'cpp')
  if (lang === 'python') return 'python'
  if (lang === 'java') return 'java'
  if (lang === 'go') return 'go'
  if (lang === 'c') return 'c'
  return 'cpp'
})

const highlightA = computed(() =>
  (detail.value?.matches || []).map((m: any) => ({
    start: Number(m.a_start_line || 0),
    end: Number(m.a_end_line || 0),
  })),
)
const highlightB = computed(() =>
  (detail.value?.matches || []).map((m: any) => ({
    start: Number(m.b_start_line || 0),
    end: Number(m.b_end_line || 0),
  })),
)

function displayUser(username: string, nickname: string, id: string) {
  const name = nickname || username || id
  return username && nickname && nickname !== username ? `${nickname} (${username})` : name
}

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function startPoll() {
  stopPoll()
  pollTimer = setInterval(() => {
    void loadStatus(true)
  }, 2000)
}

async function loadStatus(fromPoll = false) {
  if (!props.contestId) return
  if (!fromPoll) statusLoading.value = true
  try {
    const params: any = { contest_id: props.contestId }
    if (selectedBatchId.value) params.batch_id = selectedBatchId.value
    const res = await getContestSimilarityStatus(params)
    batch.value = res?.batch || null
    batches.value = res?.batches || []
    if (batch.value?.id && !selectedBatchId.value) {
      selectedBatchId.value = String(batch.value.id)
    }
    const st = batch.value?.status
    if (st === 'pending' || st === 'running') {
      running.value = true
      if (!pollTimer) startPoll()
    } else {
      running.value = false
      stopPoll()
      if (fromPoll || st === 'done' || st === 'failed') {
        await loadReport()
      }
    }
  } catch (e: unknown) {
    const err = e as { message?: string }
    if (!fromPoll) message.error(err.message || '加载查重状态失败')
  } finally {
    statusLoading.value = false
  }
}

async function loadReport() {
  if (!props.contestId) return
  reportLoading.value = true
  try {
    const params: any = {
      contest_id: props.contestId,
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      min_similarity: minSimilarity.value || '0',
    }
    if (selectedBatchId.value) params.batch_id = selectedBatchId.value
    if (filterProblemId.value) params.problem_id = filterProblemId.value
    const res = await pageContestSimilarityReport(params)
    rows.value = res?.items || []
    total.value = Number(res?.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载报告失败')
  } finally {
    reportLoading.value = false
  }
}

async function onStart() {
  if (!props.contestId) return
  running.value = true
  try {
    const data: any = {
      contest_id: props.contestId,
      threshold: threshold.value || '0.3',
    }
    if (runProblemId.value) data.problem_id = runProblemId.value
    const res = await runContestSimilarity(data)
    selectedBatchId.value = String(res?.batch_id || '')
    message.success('已开始查重')
    await loadStatus()
    startPoll()
  } catch (e: unknown) {
    running.value = false
    const err = e as { message?: string }
    message.error(err.message || '开始查重失败')
  }
}

async function openPair(row: any) {
  if (!selectedBatchId.value && !batch.value?.id) {
    message.warning('无有效批次')
    return
  }
  modalOpen.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await getContestSimilarityPairDetail({
      contest_id: props.contestId,
      batch_id: selectedBatchId.value || batch.value.id,
      problem_id: row.problem_id,
      language: row.language,
      submission_a_id: row.submission_a_id,
      submission_b_id: row.submission_b_id,
    })
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载对比失败')
    modalOpen.value = false
  } finally {
    detailLoading.value = false
  }
}

function onBatchChange(v: string) {
  selectedBatchId.value = v
  pageNum.value = 1
  void loadStatus()
  void loadReport()
}

function onPageChange(p: number, ps: number) {
  pageNum.value = p
  pageSize.value = ps
  void loadReport()
}

function onFilterChange() {
  pageNum.value = 1
  void loadReport()
}

function rowKey(r: any) {
  return `${r.submission_a_id}-${r.submission_b_id}-${r.language}-${r.problem_id}`
}

function reload() {
  void loadStatus()
  void loadReport()
}

watch(
  () => props.contestId,
  () => {
    selectedBatchId.value = ''
    pageNum.value = 1
    reload()
  },
)

onMounted(() => reload())
onBeforeUnmount(() => stopPoll())

defineExpose({ reload })
</script>

<template>
  <div class="sim-panel">
    <div class="section-head">
      <div class="section-title" style="margin-bottom: 0">相似检测</div>
      <ASpace>
        <AButton type="text" :loading="statusLoading || reportLoading" @click="reload">
          刷新
        </AButton>
      </ASpace>
    </div>

    <div class="toolbar">
      <ASpace wrap>
        <span class="label">查重范围</span>
        <ASelect
          v-model:value="runProblemId"
          :options="problemOptions"
          style="width: 260px"
          placeholder="全部题目"
          allow-clear
        />
        <span class="label">阈值</span>
        <AInputNumber
          v-model:value="threshold"
          :min="0.01"
          :max="1"
          :step="0.05"
          string-mode
          style="width: 100px"
        />
        <AButton type="primary" :loading="running" @click="onStart">开始查重</AButton>
        <span v-if="progressText" class="progress">{{ progressText }}</span>
      </ASpace>
    </div>

    <div class="toolbar secondary">
      <ASpace wrap>
        <span class="label">历史批次</span>
        <ASelect
          v-model:value="selectedBatchId"
          :options="batchOptions"
          style="width: 320px"
          placeholder="暂无批次"
          :disabled="!batchOptions.length"
          @change="onBatchChange"
        />
        <span class="label">筛题</span>
        <ASelect
          v-model:value="filterProblemId"
          :options="problemOptions"
          style="width: 200px"
          allow-clear
          placeholder="全部"
          @change="onFilterChange"
        />
        <span class="label">最低相似度</span>
        <AInputNumber
          v-model:value="minSimilarity"
          :min="0"
          :max="1"
          :step="0.05"
          string-mode
          style="width: 100px"
          @change="onFilterChange"
        />
      </ASpace>
    </div>

    <ATable
      size="small"
      bordered
      :row-key="rowKey"
      :columns="columns"
      :data-source="rows"
      :loading="reportLoading"
      :pagination="false"
      :scroll="{ x: 800 }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'user_a'">
          <EllipsisText
            :text="
              displayUser(record.user_a_username, record.user_a_nickname, record.user_a_id)
            "
          />
        </template>
        <template v-else-if="column.dataIndex === 'user_b'">
          <EllipsisText
            :text="
              displayUser(record.user_b_username, record.user_b_nickname, record.user_b_id)
            "
          />
        </template>
        <template v-else-if="column.dataIndex === 'similarity'">
          {{ Number(record.similarity || 0).toFixed(4) }}
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton type="link" size="small" @click="openPair(record)">对比</AButton>
        </template>
      </template>
    </ATable>
    <div class="pager">
      <APagination
        v-model:current="pageNum"
        v-model:page-size="pageSize"
        :total="total"
        show-size-changer
        :show-total="(t: number) => `共 ${t} 条`"
        @change="onPageChange"
      />
    </div>

    <AModal
      v-model:open="modalOpen"
      title="源码对比"
      width="90%"
      :footer="null"
      destroy-on-hidden
      :styles="{ body: { maxHeight: '80vh', overflow: 'auto' } }"
    >
      <ASpin :spinning="detailLoading">
        <div v-if="detail" class="compare">
          <div class="compare-meta">
            题 {{ detail.label || detail.problem_id }} · {{ detail.language }} · 相似度
            {{ Number(detail.similarity || 0).toFixed(4) }}
          </div>
          <div class="compare-grid">
            <div class="pane">
              <div class="pane-title">
                {{ displayUser(detail.user_a_username, detail.user_a_nickname, detail.user_a_id) }}
              </div>
              <div class="pane-editor">
                <CodeEditor
                  :model-value="detail.source_a || ''"
                  :language="editorLang"
                  readonly
                  bordered
                  theme="vs"
                  :highlight-lines="highlightA"
                />
              </div>
            </div>
            <div class="pane">
              <div class="pane-title">
                {{ displayUser(detail.user_b_username, detail.user_b_nickname, detail.user_b_id) }}
              </div>
              <div class="pane-editor">
                <CodeEditor
                  :model-value="detail.source_b || ''"
                  :language="editorLang"
                  readonly
                  bordered
                  theme="vs"
                  :highlight-lines="highlightB"
                />
              </div>
            </div>
          </div>
        </div>
      </ASpin>
    </AModal>
  </div>
</template>

<style scoped>
.sim-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.section-title {
  font-weight: 600;
  font-size: 15px;
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.toolbar.secondary {
  padding-top: 4px;
}
.label {
  color: var(--ant-color-text-secondary, #666);
  font-size: 13px;
}
.progress {
  color: var(--ant-color-primary, #1677ff);
  font-size: 13px;
}
.pager {
  display: flex;
  justify-content: flex-end;
}
.compare-meta {
  margin-bottom: 12px;
  color: var(--ant-color-text-secondary, #666);
}
.compare-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  min-height: 70vh;
}
.pane {
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.pane-title {
  font-weight: 500;
  margin-bottom: 8px;
}
.pane-editor {
  flex: 1;
  min-height: 60vh;
}
@media (max-width: 960px) {
  .compare-grid {
    grid-template-columns: 1fr;
  }
}
</style>
