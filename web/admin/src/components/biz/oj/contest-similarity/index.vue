<script setup lang="ts">
/**
 * 竞赛相似检测：选题查重 → 团/对双视图报告 → 分析图表 → 双栏对比。
 */
import { CodeEditor } from '@/lib/code-editor'
import { message } from 'antdv-next'
import { BarChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import VChart from 'vue-echarts'

import {
  getContestSimilarityPairDetail,
  getContestSimilarityStatus,
  pageContestSimilarityReport,
  runContestSimilarity,
} from '@/api/biz/oj-contest'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import { withEllipsisColumns } from '@/lib/ui/table'

use([CanvasRenderer, BarChart, GridComponent, TooltipComponent, LegendComponent])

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

const viewMode = ref<'cluster' | 'pair'>('cluster')
const viewOptions = [
  { label: '按团查看', value: 'cluster' },
  { label: '按对查看', value: 'pair' },
]

const filterProblemId = ref('')
const filterUserA = ref('')
const filterUserB = ref('')
const filterLanguage = ref('')
const simOrder = ref<'desc' | 'asc'>('desc')
const runProblemId = ref('')
const threshold = ref('0.3')
const minSimilarity = ref('0.7')

const languageOptions = [
  { label: '全部语言', value: '' },
  { label: 'cpp', value: 'cpp' },
  { label: 'c', value: 'c' },
  { label: 'java', value: 'java' },
  { label: 'python', value: 'python' },
  { label: 'go', value: 'go' },
]

const simOrderOptions = [
  { label: '相似度降序', value: 'desc' },
  { label: '相似度升序', value: 'asc' },
]
const running = ref(false)
const statusLoading = ref(false)
const reportLoading = ref(false)
const deadLetters = ref<Array<{ job_id: string; problem_id: string; language: string; attempts: number }>>([])
const retrying = ref('')
const batch = ref<any>(null)
const batches = ref<any[]>([])
const selectedBatchId = ref('')

const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const rows = ref<any[]>([])
const clusters = ref<any[]>([])

/** 左侧选中团 + 右侧团内对分页 */
const selectedClusterKey = ref('')
const selectedCluster = ref<any>(null)
const clusterPairs = ref<any[]>([])
const clusterPairsLoading = ref(false)
const clusterPairPage = ref(1)
const clusterPairPageSize = ref(20)
const clusterPairTotal = ref(0)

const modalOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<any>(null)

const chartsOpen = ref(false)
const chartsLoading = ref(false)
const stats = ref<any>(null)

let pollTimer: ReturnType<typeof setInterval> | null = null

const columns = withEllipsisColumns([
  { title: '题号', dataIndex: 'label', width: 72 },
  { title: '用户 A', dataIndex: 'user_a', width: 140 },
  { title: '用户 B', dataIndex: 'user_b', width: 140 },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '相似度', dataIndex: 'similarity', width: 100 },
  { title: '操作', dataIndex: 'action', width: 90, fixed: 'right' as const },
])

const pairInnerColumns = withEllipsisColumns([
  { title: '用户 A', dataIndex: 'user_a', width: 140 },
  { title: '用户 B', dataIndex: 'user_b', width: 140 },
  { title: '相似度', dataIndex: 'similarity', width: 100 },
  { title: '操作', dataIndex: 'action', width: 90 },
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

const histOption = computed(() => {
  const buckets = stats.value?.hist_buckets || []
  return {
    tooltip: { trigger: 'axis' },
    grid: { left: 48, right: 24, top: 32, bottom: 40 },
    xAxis: {
      type: 'category',
      data: buckets.map((b: any) => `${b.from}-${b.to}`),
      axisLabel: { rotate: 30 },
    },
    yAxis: { type: 'value', minInterval: 1, name: '对数' },
    series: [
      {
        type: 'bar',
        data: buckets.map((b: any) => Number(b.count || 0)),
        itemStyle: { color: '#1677ff' },
      },
    ],
  }
})

const problemOption = computed(() => {
  const list = stats.value?.problem_stats || []
  return {
    tooltip: { trigger: 'axis' },
    legend: { data: ['可疑对数', '最高相似度'] },
    grid: { left: 48, right: 56, top: 40, bottom: 40 },
    xAxis: {
      type: 'category',
      data: list.map((p: any) => p.label || p.problem_id),
    },
    yAxis: [
      { type: 'value', name: '对数', minInterval: 1 },
      { type: 'value', name: '相似度', min: 0, max: 1 },
    ],
    series: [
      {
        name: '可疑对数',
        type: 'bar',
        data: list.map((p: any) => Number(p.pair_count || 0)),
        itemStyle: { color: '#1677ff' },
      },
      {
        name: '最高相似度',
        type: 'bar',
        yAxisIndex: 1,
        data: list.map((p: any) => Number(p.max_similarity || 0)),
        itemStyle: { color: '#fa8c16' },
      },
    ],
  }
})

const sizeOption = computed(() => {
  const list = stats.value?.size_buckets || []
  return {
    tooltip: { trigger: 'axis' },
    grid: { left: 48, right: 24, top: 32, bottom: 32 },
    xAxis: {
      type: 'category',
      data: list.map((b: any) => `${b.label} 人`),
    },
    yAxis: { type: 'value', minInterval: 1, name: '团数' },
    series: [
      {
        type: 'bar',
        data: list.map((b: any) => Number(b.count || 0)),
        itemStyle: { color: '#52c41a' },
      },
    ],
  }
})

function displayUser(username: string, nickname: string, id: string) {
  const name = nickname || username || id
  return username && nickname && nickname !== username ? `${nickname} (${username})` : name
}

function similarityClass(v: unknown) {
  const n = Number(v || 0)
  if (n >= 0.9) return 'sim-high'
  if (n >= 0.7) return 'sim-mid'
  return 'sim-low'
}

function clusterTitle(c: any) {
  return `题 ${c.label || c.problem_id} · ${c.language} · ${c.member_count || 0} 人 · 最高 ${Number(c.max_similarity || 0).toFixed(2)} · ${c.pair_count || 0} 对`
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

function reportBaseParams() {
  const params: any = {
    contest_id: props.contestId,
    min_similarity: minSimilarity.value || '0',
  }
  if (selectedBatchId.value) params.batch_id = selectedBatchId.value
  if (filterProblemId.value) params.problem_id = filterProblemId.value
  return params
}

/** 明细检索：用户 A/B、语言、相似度全序方向。 */
function pairSearchParams() {
  const params: any = {
    sim_order: simOrder.value || 'desc',
  }
  const a = filterUserA.value.trim()
  const b = filterUserB.value.trim()
  const lang = filterLanguage.value.trim()
  if (a) params.user_a = a
  if (b) params.user_b = b
  if (lang) params.language = lang
  return params
}

async function loadStatus(fromPoll = false) {
  if (!props.contestId) return
  if (!fromPoll) statusLoading.value = true
  try {
    const params: any = { contest_id: props.contestId }
    if (selectedBatchId.value) params.batch_id = selectedBatchId.value
    const res = await getContestSimilarityStatus(params)
    deadLetters.value = res?.dead_letters || []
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

function resetClusterSelection() {
  selectedClusterKey.value = ''
  selectedCluster.value = null
  clusterPairs.value = []
  clusterPairPage.value = 1
  clusterPairTotal.value = 0
}

function clusterPanelKey(c: any) {
  return String(c.cluster_key || `${c.problem_id}:${c.language}`)
}

function clusterListTitle(c: any) {
  return `题 ${c.label || c.problem_id} · ${c.language}`
}

function clusterListMeta(c: any) {
  return `${c.member_count || 0} 人 · 最高 ${Number(c.max_similarity || 0).toFixed(2)} · ${c.pair_count || 0} 对`
}

async function loadReport() {
  if (!props.contestId) return
  reportLoading.value = true
  try {
    const params: any = {
      ...reportBaseParams(),
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      group_by: viewMode.value === 'cluster' ? 'cluster' : 'pair',
    }
    if (viewMode.value === 'pair') {
      Object.assign(params, pairSearchParams())
    }
    const res = await pageContestSimilarityReport(params)
    if (viewMode.value === 'cluster') {
      clusters.value = res?.clusters || []
      rows.value = []
      // 优先保留当前选中；否则默认第一项
      const keep = clusters.value.find((c: any) => clusterPanelKey(c) === selectedClusterKey.value)
      if (keep) {
        selectedCluster.value = keep
        void loadClusterPairs()
      } else if (clusters.value.length) {
        selectCluster(clusters.value[0])
      } else {
        resetClusterSelection()
      }
    } else {
      rows.value = res?.items || []
      clusters.value = []
      resetClusterSelection()
    }
    total.value = Number(res?.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载报告失败')
  } finally {
    reportLoading.value = false
  }
}

/** 右侧团内对分页拉取。 */
async function loadClusterPairs() {
  const key = selectedClusterKey.value
  if (!props.contestId || !key) {
    clusterPairs.value = []
    clusterPairTotal.value = 0
    return
  }
  clusterPairsLoading.value = true
  try {
    const search = pairSearchParams()
    delete search.language // 团内语言已定
    const res = await pageContestSimilarityReport({
      ...reportBaseParams(),
      ...search,
      group_by: 'cluster_pairs',
      cluster_key: key,
      page: String(clusterPairPage.value),
      page_size: String(clusterPairPageSize.value),
    })
    clusterPairs.value = res?.items || []
    clusterPairTotal.value = Number(res?.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载团内对失败')
    clusterPairs.value = []
    clusterPairTotal.value = 0
  } finally {
    clusterPairsLoading.value = false
  }
}

function selectCluster(c: any) {
  const key = clusterPanelKey(c)
  selectedClusterKey.value = key
  selectedCluster.value = c
  clusterPairPage.value = 1
  void loadClusterPairs()
}

function onClusterPairPageChange(p: number, ps: number) {
  clusterPairPage.value = p
  clusterPairPageSize.value = ps
  void loadClusterPairs()
}

async function openCharts() {
  if (!props.contestId) return
  chartsOpen.value = true
  chartsLoading.value = true
  stats.value = null
  try {
    // stats 为聚合接口，不传分页（禁止大 page 当 list）
    const res = await pageContestSimilarityReport({
      ...reportBaseParams(),
      group_by: 'stats',
    })
    stats.value = res?.stats || null
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载分析失败')
    chartsOpen.value = false
  } finally {
    chartsLoading.value = false
  }
}

async function retryJob(jobId: string) {
  if (!props.contestId || retrying.value) return
  retrying.value = jobId
  try {
    await runContestSimilarity({ contest_id: String(props.contestId), retry_job_id: jobId })
    message.success('已重新排队')
  } catch (e: unknown) {
    message.error((e as Error).message || '重试失败')
  } finally {
    retrying.value = ''
    await loadStatus()
  }
}

let pendingRequest: { payload: string; id: string } | undefined
async function onStart() {
  if (running.value || !props.contestId) return
  running.value = true
  try {
    const data: any = {
      contest_id: props.contestId,
      threshold: threshold.value || '0.3',
    }
    if (runProblemId.value) data.problem_id = runProblemId.value
    const payload = JSON.stringify(data)
    if (pendingRequest?.payload !== payload) {
      const id = Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, '0')).join('')
      pendingRequest = { payload, id }
    }
    const res = await runContestSimilarity({ ...data, request_id: pendingRequest.id })
    pendingRequest = undefined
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

/** 明细用户/语言检索：对视图整表刷新；团视图只刷右侧。 */
function onPairSearch() {
  if (viewMode.value === 'cluster') {
    clusterPairPage.value = 1
    void loadClusterPairs()
    return
  }
  pageNum.value = 1
  void loadReport()
}

function onPairSearchReset() {
  filterUserA.value = ''
  filterUserB.value = ''
  filterLanguage.value = ''
  simOrder.value = 'desc'
  onPairSearch()
}

function rowKey(r: any) {
  return `${r.submission_a_id}-${r.submission_b_id}-${r.language}-${r.problem_id}`
}

function reload() {
  void loadStatus()
  void loadReport()
}

watch(viewMode, () => {
  pageNum.value = 1
  resetClusterSelection()
  void loadReport()
})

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
        <AButton :disabled="!selectedBatchId && !batch?.id" @click="openCharts">分析</AButton>
        <AButton type="text" :loading="statusLoading || reportLoading" @click="reload">
          刷新
        </AButton>
      </ASpace>
    </div>

    <div class="hint">
      判定规则：仅正式 AC；每用户每题每语言取最新一份源码；同题同语言至少 2 份才比对。启动「阈值」交给引擎，报告再用「最低相似度」过滤。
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

    <div v-for="job in deadLetters" :key="job.job_id" class="toolbar">
      题目 {{ job.problem_id }} · {{ job.language }} 已失败 {{ job.attempts }} 次
      <AButton :loading="retrying === job.job_id" :disabled="!!retrying" @click="retryJob(job.job_id)">重试该任务</AButton>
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
        <ASegmented v-model:value="viewMode" :options="viewOptions" />
      </ASpace>
    </div>

    <ASpin :spinning="reportLoading">
      <template v-if="viewMode === 'cluster'">
        <AEmpty v-if="!clusters.length" description="暂无嫌疑团" />
        <div v-else class="cluster-split">
          <aside class="cluster-aside">
            <div class="cluster-aside-head">嫌疑团</div>
            <div class="cluster-list">
              <button
                v-for="c in clusters"
                :key="clusterPanelKey(c)"
                type="button"
                class="cluster-item"
                :class="{ active: selectedClusterKey === clusterPanelKey(c) }"
                @click="selectCluster(c)"
              >
                <div class="cluster-item-title">{{ clusterListTitle(c) }}</div>
                <div class="cluster-item-meta">{{ clusterListMeta(c) }}</div>
              </button>
            </div>
            <div class="cluster-aside-pager">
              <APagination
                v-model:current="pageNum"
                v-model:page-size="pageSize"
                size="small"
                :total="total"
                simple
                :show-total="(t: number) => `共 ${t} 团`"
                @change="onPageChange"
              />
            </div>
          </aside>
          <section class="cluster-main">
            <template v-if="selectedCluster">
              <div class="cluster-main-head">
                <div class="cluster-main-title">{{ clusterTitle(selectedCluster) }}</div>
              </div>
              <div class="detail-search">
                <ASpace wrap>
                  <AInput
                    v-model:value="filterUserA"
                    allow-clear
                    placeholder="用户 A"
                    style="width: 140px"
                    @press-enter="onPairSearch"
                  />
                  <AInput
                    v-model:value="filterUserB"
                    allow-clear
                    placeholder="用户 B"
                    style="width: 140px"
                    @press-enter="onPairSearch"
                  />
                  <ASelect
                    v-model:value="simOrder"
                    :options="simOrderOptions"
                    style="width: 130px"
                    @change="onPairSearch"
                  />
                  <AButton type="primary" @click="onPairSearch">搜索</AButton>
                  <AButton @click="onPairSearchReset">重置</AButton>
                </ASpace>
              </div>
              <ASpin :spinning="clusterPairsLoading">
                <ATable
                  size="small"
                  bordered
                  :row-key="rowKey"
                  :columns="pairInnerColumns"
                  :data-source="clusterPairs"
                  :pagination="false"
                  :scroll="{ x: 520 }"
                >
                  <template #bodyCell="{ column, record }">
                    <template v-if="column.dataIndex === 'user_a'">
                      <EllipsisText
                        :text="
                          displayUser(
                            record.user_a_username,
                            record.user_a_nickname,
                            record.user_a_id,
                          )
                        "
                      />
                    </template>
                    <template v-else-if="column.dataIndex === 'user_b'">
                      <EllipsisText
                        :text="
                          displayUser(
                            record.user_b_username,
                            record.user_b_nickname,
                            record.user_b_id,
                          )
                        "
                      />
                    </template>
                    <template v-else-if="column.dataIndex === 'similarity'">
                      <span :class="similarityClass(record.similarity)">
                        {{ Number(record.similarity || 0).toFixed(4) }}
                      </span>
                    </template>
                    <template v-else-if="column.dataIndex === 'action'">
                      <AButton type="link" size="small" @click="openPair(record)">对比</AButton>
                    </template>
                  </template>
                </ATable>
                <div class="cluster-pager">
                  <APagination
                    v-model:current="clusterPairPage"
                    v-model:page-size="clusterPairPageSize"
                    size="small"
                    :total="clusterPairTotal"
                    show-size-changer
                    :page-size-options="['10', '20', '50', '100']"
                    :show-total="(t: number) => `共 ${t} 对`"
                    @change="onClusterPairPageChange"
                  />
                </div>
              </ASpin>
            </template>
            <AEmpty v-else description="请选择左侧嫌疑团" />
          </section>
        </div>
      </template>

      <template v-else>
        <div class="detail-search">
          <ASpace wrap>
            <AInput
              v-model:value="filterUserA"
              allow-clear
              placeholder="用户 A"
              style="width: 140px"
              @press-enter="onPairSearch"
            />
            <AInput
              v-model:value="filterUserB"
              allow-clear
              placeholder="用户 B"
              style="width: 140px"
              @press-enter="onPairSearch"
            />
            <ASelect
              v-model:value="filterLanguage"
              :options="languageOptions"
              style="width: 120px"
              allow-clear
              placeholder="语言"
            />
            <ASelect
              v-model:value="simOrder"
              :options="simOrderOptions"
              style="width: 130px"
              @change="onPairSearch"
            />
            <AButton type="primary" @click="onPairSearch">搜索</AButton>
            <AButton @click="onPairSearchReset">重置</AButton>
          </ASpace>
        </div>
        <ATable
          size="small"
          bordered
          :row-key="rowKey"
          :columns="columns"
          :data-source="rows"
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
              <span :class="similarityClass(record.similarity)">
                {{ Number(record.similarity || 0).toFixed(4) }}
              </span>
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
            :page-size-options="['10', '20', '50', '100']"
            :show-total="(t: number) => `共 ${t} 对`"
            @change="onPageChange"
          />
        </div>
      </template>
    </ASpin>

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

    <AModal
      v-model:open="chartsOpen"
      title="相似检测分析"
      width="960px"
      :footer="null"
      destroy-on-hidden
      :styles="{ body: { maxHeight: '80vh', overflow: 'auto' } }"
    >
      <ASpin :spinning="chartsLoading">
        <div v-if="stats" class="charts-body">
          <div class="charts-summary">
            <AStatistic title="可疑对数" :value="Number(stats.pair_count || 0)" />
            <AStatistic title="嫌疑团数" :value="Number(stats.cluster_count || 0)" />
            <AStatistic
              title="最高相似度"
              :value="Number(stats.max_similarity || 0)"
              :precision="4"
            />
          </div>
          <div class="chart-block">
            <div class="chart-title">相似度分布</div>
            <VChart class="chart" :option="histOption" autoresize />
          </div>
          <div class="chart-block">
            <div class="chart-title">按题统计</div>
            <VChart class="chart" :option="problemOption" autoresize />
          </div>
          <div class="chart-block">
            <div class="chart-title">嫌疑团规模</div>
            <VChart class="chart chart-sm" :option="sizeOption" autoresize />
          </div>
        </div>
        <AEmpty v-else-if="!chartsLoading" description="暂无分析数据" />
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
.hint {
  color: var(--ant-color-text-secondary, #8c8c8c);
  font-size: 12px;
  line-height: 1.5;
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
.cluster-split {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 12px;
  min-height: 420px;
  border: 1px solid rgba(0, 0, 0, 0.06);
  border-radius: 0;
  overflow: hidden;
}
.cluster-aside {
  display: flex;
  flex-direction: column;
  border-right: 1px solid rgba(0, 0, 0, 0.06);
  background: rgba(0, 0, 0, 0.02);
  min-height: 0;
}
.cluster-aside-head {
  padding: 10px 12px;
  font-weight: 600;
  font-size: 13px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.06);
}
.cluster-list {
  flex: 1;
  overflow: auto;
  min-height: 0;
}
.cluster-item {
  display: block;
  width: 100%;
  text-align: left;
  border: 0;
  border-radius: 0;
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  background: transparent;
  padding: 10px 12px;
  cursor: pointer;
}
.cluster-item:hover {
  background: rgba(22, 119, 255, 0.06);
}
.cluster-item.active {
  background: rgba(22, 119, 255, 0.1);
}
.cluster-item-title {
  font-size: 13px;
  font-weight: 500;
  color: rgba(0, 0, 0, 0.88);
}
.cluster-item-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--ant-color-text-secondary, #8c8c8c);
}
.cluster-aside-pager {
  padding: 8px;
  border-top: 1px solid rgba(0, 0, 0, 0.06);
}
.cluster-main {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  min-width: 0;
}
.cluster-main-title {
  font-weight: 600;
  font-size: 14px;
}
.detail-search {
  margin-bottom: 8px;
}
.cluster-pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 8px;
}
@media (max-width: 960px) {
  .cluster-split {
    grid-template-columns: 1fr;
  }
  .cluster-aside {
    border-right: 0;
    border-bottom: 1px solid rgba(0, 0, 0, 0.06);
    max-height: 240px;
  }
}
.sim-high {
  color: #cf1322;
  font-weight: 600;
}
.sim-mid {
  color: #d46b08;
  font-weight: 500;
}
.sim-low {
  color: rgba(0, 0, 0, 0.65);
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
.charts-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.charts-summary {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
}
.chart-block {
  border: 1px solid rgba(0, 0, 0, 0.06);
  border-radius: 0;
  padding: 12px;
}
.chart-title {
  font-weight: 500;
  margin-bottom: 8px;
}
.chart {
  height: 280px;
  width: 100%;
}
.chart-sm {
  height: 220px;
}
@media (max-width: 960px) {
  .compare-grid {
    grid-template-columns: 1fr;
  }
  .charts-summary {
    grid-template-columns: 1fr;
  }
}
</style>
