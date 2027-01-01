<script setup lang="ts">
/**
 * 可复用提交工作台：题面 / 评测 / 历史 + 编辑器。
 * 槽：header-left（顶栏左侧业务区）、header-extra、toolbar-extra。
 */
import { CodeEditor } from '@/lib/code-editor'
import { ProblemStatement } from '@/lib/markdown'
import {
  DEFAULT_LANGUAGE,
  filterLanguageOptions,
  STARTER_TEMPLATES,
  starterTemplate,
} from '@/lib/oj/languages'
import { normalizeVerdict, verdictColor, verdictLabel } from '@/lib/oj/verdict'
import { message, useBreakpoint } from 'antdv-next'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { createSubmission, getWorkbenchResult, pageWorkbenchHistory } from '@/api/biz/oj'
import { useUserStore } from '@/stores/user'

defineOptions({ name: 'SubmitWorkbench' })

const props = withDefaults(
  defineProps<{
    problem: any | null
    loading?: boolean
    problemId: string
    /** 竞赛场景传入，用于提交/历史隔离 */
    contestId?: string
    allowSample?: boolean
    backTooltip?: string
    loginRedirect?: string
    /** 顶栏展示题号；竞赛可传 label */
    displayKey?: string
  }>(),
  {
    loading: false,
    contestId: '',
    allowSample: true,
    backTooltip: '返回',
    loginRedirect: '',
    displayKey: '',
  },
)

const emit = defineEmits<{
  back: []
}>()

const router = useRouter()
const userStore = useUserStore()
const id = computed(() => String(props.problemId || ''))
const contestId = computed(() => String(props.contestId || ''))
const problem = computed(() => props.problem)
const loading = computed(() => !!props.loading)

/** Tooltip 挂到 body，避免贴边时撑出父级滚动条导致抖动 */
function tipPopupContainer() {
  return document.body
}

/** 按题目允许语言过滤；空限制时展示全部。 */
const languageOptions = computed(() => filterLanguageOptions(problem.value?.languages))

const difficultyMap: Record<string, string> = {
  '1': '入门',
  '2': '普及',
  '3': '提高',
  '4': '省选',
  '5': 'NOI',
}

const SPLIT_KEY = 'oj-workbench-split'
const SPLIT_MIN = 20
const SPLIT_MAX = 80

/** 读取记忆的左栏百分比，非法值回落 50。 */
function loadSplit(): number {
  const raw = Number(localStorage.getItem(SPLIT_KEY))
  if (!Number.isFinite(raw) || raw <= 0) return 50
  return Math.min(SPLIT_MAX, Math.max(SPLIT_MIN, raw))
}

const leftPercent = ref(loadSplit())
/** 左栏 Tab：题目详情 | 评测结果 | 提交历史 */
const leftTab = ref<'description' | 'result' | 'history'>('description')
// 窄屏竖排分栏
const screens = useBreakpoint()
const isNarrow = computed(() => !screens.value?.md)

const language = ref(DEFAULT_LANGUAGE)
const sourceCode = ref(starterTemplate(DEFAULT_LANGUAGE))
const submitting = ref(false)
/** 当前正在提交的类型，用于按钮 loading 区分 */
const submittingKind = ref<'formal' | 'sample' | null>(null)
/** 练习正式提交默认公开源码；当前页面内保留用户选择 */
const sourcePublic = ref(true)

const topKey = computed(
  () => props.displayKey || problem.value?.label || problem.value?.problem_key || '',
)

// 本页评测结果（走工作台专用 result API，不含源码/逐测点）
const submission = ref<any>(null)
const caseStats = ref<{ verdict: string; count: string | number }[]>([])
const resultLoading = ref(false)
let pollTimer: ReturnType<typeof setInterval> | null = null

// 本题「我的提交」历史（左栏分页表；本人数据可见，仅不含源码）
const historyPage = ref(1)
const historyPageSize = ref(10)
const historyTotal = ref(0)
const historyLoading = ref(false)
const historyItems = ref<any[]>([])
const historyBodyRef = ref<HTMLElement>()
const historyColumns = [
  { title: 'ID', dataIndex: 'id', width: 72 },
  { title: '来源', dataIndex: 'source', width: 72 },
  { title: '类型', dataIndex: 'submit_kind', width: 72 },
  { title: '源码', dataIndex: 'source_public', width: 68 },
  { title: '结果', dataIndex: 'verdict', width: 128 },
  { title: '语言', dataIndex: 'language', width: 64 },
  { title: '时间', dataIndex: 'time_ms', width: 80 },
  { title: '内存', dataIndex: 'memory_kb', width: 88 },
  { title: '通过', dataIndex: 'pass_count', width: 72 },
  { title: '提交时间', dataIndex: 'created_at', width: 160 },
  { title: '操作', dataIndex: 'action', width: 72, fixed: 'right' as const },
]
/** 有数据时表头 sticky，滚动容器为表体区域（同 admin PageTable） */
const historySticky = computed(() => {
  if (!historyItems.value.length) return false
  return { getContainer: () => historyBodyRef.value as HTMLElement }
})

// 历史详情弹窗（点 ID / 行 / 详情）
const historyDetailOpen = ref(false)
const historyDetailLoading = ref(false)
const historyDetail = ref<any>(null)
const historyDetailStats = ref<{ verdict: string; count: string | number }[]>([])

const currentVerdict = computed(() =>
  normalizeVerdict(submission.value?.status, submission.value?.verdict),
)

/** 是否仍在排队/评测中，决定是否继续轮询。 */
function isPending(s: any) {
  const st = String(s?.status || '').toLowerCase()
  const v = String(s?.verdict || '')
  return (
    ['pending', 'queued', 'judging', 'running'].includes(st) || v === 'Pending' || v === 'Judging'
  )
}

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

/** 把指定源码回填到右侧编辑器。 */
function applyCodeToEditor(code: string | undefined | null, lang?: string) {
  if (code == null || code === '') {
    message.warning('该提交没有源码')
    return
  }
  if (lang) language.value = lang
  sourceCode.value = code
  message.success('已加载到编辑器')
}

/** 把当前结果中的源码回填到右侧编辑器。 */
function applySubmissionCode() {
  applyCodeToEditor(submission.value?.source_code, submission.value?.language)
}

/**
 * 拉取工作台评测结果摘要；终态则停止轮询。
 * @param applyToEditor 历史点击时回填编辑器（轮询过程不再覆盖）
 */
async function loadSubmission(sid: string, applyToEditor = false) {
  if (!sid) return
  resultLoading.value = true
  try {
    const resp = await getWorkbenchResult(sid)
    submission.value = resp.result
    caseStats.value = resp.case_stats || []
    if (applyToEditor && resp.result?.source_code != null) {
      if (resp.result.language) language.value = resp.result.language
      sourceCode.value = resp.result.source_code
    }
    if (!isPending(submission.value)) stopPoll()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载评测结果失败')
    stopPoll()
  } finally {
    resultLoading.value = false
  }
}

/** 切到「评测结果」Tab 并开始 2s 轮询，直至终态。 */
function startPoll(sid: string, applyToEditor = false) {
  stopPoll()
  leftTab.value = 'result'
  void loadSubmission(sid, applyToEditor)
  pollTimer = setInterval(() => {
    void loadSubmission(sid, false)
  }, 2000)
}

/** 通过进度：接口 pass/total。 */
const passProgress = computed(() => {
  const pass = Number(submission.value?.pass_count)
  const total = Number(submission.value?.total_count)
  if (Number.isFinite(total) && total > 0) {
    return { pass: Number.isFinite(pass) ? pass : 0, total }
  }
  return null
})

/** 结果主色 tone，驱动 hero 背景。 */
function verdictTone(v: string) {
  const key = String(v || '')
  if (key === 'AC') return 'ac'
  if (key === 'WA') return 'wa'
  if (key === 'TLE' || key === 'MLE') return 'tle'
  if (key === 'RE') return 're'
  if (key === 'CE') return 'ce'
  if (key === 'Pending' || key === 'Judging' || key === 'Queued') return 'pending'
  return 'other'
}

/** 题面切换时校准语言与模板骨架。 */
watch(
  () => props.problem,
  (p) => {
    if (!p) return
    const opts = languageOptions.value
    if (opts.length && !opts.some((o) => o.value === language.value)) {
      language.value = opts[0].value
      sourceCode.value = starterTemplate(language.value)
    }
  },
  { immediate: true },
)

/** 切题时清空本页评测态并刷新历史。 */
watch(
  () => props.problemId,
  () => {
    stopPoll()
    submission.value = null
    caseStats.value = []
    historyPage.value = 1
    historyItems.value = []
    if (leftTab.value === 'history') void loadHistory()
  },
)

/** 拖动结束后按比例记忆左栏宽度。 */
function onResizeEnd(sizes: (number | string)[]) {
  const total = Number(sizes[0]) + Number(sizes[1])
  if (!total) return
  leftPercent.value = Math.round((Number(sizes[0]) / total) * 1000) / 10
  localStorage.setItem(SPLIT_KEY, String(leftPercent.value))
}

function onLanguageChange(lang: string) {
  // 编辑器为空或仍是模板时跟随语言换骨架；已写代码则保留内容仅切高亮
  const isTemplate = Object.values(STARTER_TEMPLATES).includes(sourceCode.value)
  if (isTemplate || !sourceCode.value.trim()) {
    sourceCode.value = starterTemplate(lang)
  }
}

function onReset() {
  sourceCode.value = starterTemplate(language.value)
}

function copyText(text: string, tip = '已复制') {
  navigator.clipboard?.writeText(text || '').then(
    () => message.success(tip),
    () => message.error('复制失败'),
  )
}

function goBack() {
  emit('back')
}

/**
 * 分页加载当前用户、当前题目的提交历史。
 */
async function loadHistory() {
  // 1. 未登录清空列表
  if (!userStore.isLogin) {
    historyItems.value = []
    historyTotal.value = 0
    return
  }
  // 2. 工作台专用历史接口（本人 + 本题，精简字段）
  historyLoading.value = true
  try {
    const resp = await pageWorkbenchHistory({
      page: String(historyPage.value),
      page_size: String(historyPageSize.value),
      problem_id: id.value,
      contest_id: contestId.value || undefined,
    })
    historyItems.value = resp.items ?? []
    historyTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载提交历史失败')
  } finally {
    historyLoading.value = false
  }
}

function onHistoryPageChange(page: number, size: number) {
  historyPage.value = page
  historyPageSize.value = size
  void loadHistory()
}

/**
 * 点历史 ID / 行 / 详情：弹窗展示评测信息、测点统计与源码。
 */
async function openHistoryItem(record: any) {
  // 1. 校验提交 ID，打开弹窗并进入加载态
  const sid = String(record?.id || '')
  if (!sid) return
  historyDetailOpen.value = true
  historyDetailLoading.value = true
  historyDetail.value = null
  historyDetailStats.value = []
  try {
    // 2. 拉工作台专用 result（含本人源码与 judge_message）
    const resp = await getWorkbenchResult(sid)
    historyDetail.value = resp.result
    historyDetailStats.value = resp.case_stats || []
  } catch (e: unknown) {
    // 3. 失败提示并关闭，避免空弹窗挂起
    const err = e as { message?: string }
    message.error(err.message || '加载提交详情失败')
    historyDetailOpen.value = false
  } finally {
    historyDetailLoading.value = false
  }
}

/** 弹窗内：回填编辑器并关闭，方便改完再交。 */
function applyHistoryCodeAndClose() {
  applyCodeToEditor(historyDetail.value?.source_code, historyDetail.value?.language)
  historyDetailOpen.value = false
}

// 切入「提交历史」时拉列表
watch(leftTab, (tab) => {
  if (tab === 'history') void loadHistory()
})

let pendingSubmission: { payload: string, requestId: string } | undefined

/**
 * 提交代码：sample 仅测样例；formal 跑正式测例。
 */
async function onSubmit(kind: 'formal' | 'sample' = 'formal') {
  if (submitting.value) return
  // 1. 未登录跳转登录，带回本页；代码为空直接提示
  if (!userStore.isLogin) {
    const redirect = props.loginRedirect || `/problems/${id.value}`
    router.push({ path: '/login', query: { redirect } })
    return
  }
  if (!sourceCode.value.trim()) {
    message.warning('请输入代码')
    return
  }
  // 2. 创建提交；成功后切左栏「评测结果」并轮询
  submitting.value = true
  submittingKind.value = kind
  try {
    const request = {
      problem_id: id.value,
      language: language.value,
      source_code: sourceCode.value,
      submit_kind: kind,
      contest_id: contestId.value || undefined,
      source_public: (kind === 'formal' && !contestId.value && sourcePublic.value ? '1' : '0') as '0' | '1',
    }
    const payload = JSON.stringify(request)
    if (pendingSubmission?.payload !== payload) {
      const random = crypto.getRandomValues(new Uint8Array(16))
      const requestId = Array.from(random, byte => byte.toString(16).padStart(2, '0')).join('')
      pendingSubmission = { payload, requestId }
    }
    const resp = await createSubmission({ ...request, request_id: pendingSubmission.requestId })
    const sid = String(resp?.id || '')
    if (!sid) {
      message.error('提交成功但未返回编号')
      return
    }
    pendingSubmission = undefined
    message.success(kind === 'sample' ? '已开始样例测试' : '提交成功')
    submission.value = {
      id: sid,
      status: 'pending',
      verdict: 'Pending',
      submit_kind: kind,
      source: contestId.value ? 'contest' : 'problem',
      contest_id: contestId.value || '0',
      source_public: kind === 'formal' && !contestId.value && sourcePublic.value ? '1' : '0',
    }
    caseStats.value = []
    startPoll(sid)
    historyPage.value = 1
    void loadHistory()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '提交失败')
  } finally {
    submitting.value = false
    submittingKind.value = null
  }
}

function submitKindLabel(kind?: string) {
  return kind === 'sample' ? '测试' : '正式'
}

onBeforeUnmount(stopPoll)
</script>

<template>
  <!-- 独立壳：整页锁死，页面级零滚动，左右栏内部各自滚动；整页组件去圆角（含派生圆角令牌） -->
  <AConfigProvider
    :theme="{ token: { borderRadius: 0, borderRadiusXS: 0, borderRadiusSM: 0, borderRadiusLG: 0 } }"
  >
    <ALayout class="workbench">
      <!-- IDE 顶栏 -->
      <ALayoutHeader class="topbar">
        <AFlex align="center" :gap="12" class="topbar-inner">
          <!-- 左簇：返回 + header-left 业务槽 + 题号/标题 -->
          <AFlex align="center" :gap="8" class="topbar-brand">
            <ATooltip :title="backTooltip">
              <AButton type="text" size="small" class="topbar-icon-btn" @click="goBack">
                <template #icon><IconParkBack /></template>
              </AButton>
            </ATooltip>
            <slot name="header-left" />
            <template v-if="problem">
              <ATypographyText type="secondary" class="pid">{{ topKey }}</ATypographyText>
              <ATypographyText strong :ellipsis="{ tooltip: problem.title }" class="title">
                {{ problem.title }}
              </ATypographyText>
            </template>
          </AFlex>
          <AFlex v-if="problem" flex="1" align="center" justify="center" :gap="8" class="meta">
            <slot name="header-extra" />
            <ATag>{{ difficultyMap[problem.difficulty] || '-' }}</ATag>
            <ATag>{{ problem.time_limit_ms }} ms</ATag>
            <ATag>{{ problem.memory_limit_mb }} MB</ATag>
            <ATag v-for="t in problem.tags || []" :key="t" color="blue">{{ t }}</ATag>
          </AFlex>
          <AFlex v-else flex="1">
            <slot name="header-extra" />
          </AFlex>
          <slot name="toolbar-extra" />
        </AFlex>
      </ALayoutHeader>

      <ALayoutContent class="workbench-body">
        <ASpin :spinning="loading" class="body-spin">
          <ASplitter v-if="problem" class="splitter" :vertical="isNarrow" @resize-end="onResizeEnd">
            <!-- 左栏：LeetCode 式 Tab（题目详情 / 评测结果） -->
            <ASplitterPanel
              :default-size="`${leftPercent}%`"
              :min="`${SPLIT_MIN}%`"
              :max="`${SPLIT_MAX}%`"
            >
              <ACard variant="borderless" class="pane-card">
                <ATabs v-model:active-key="leftTab" class="left-tabs" size="small">
                  <ATabPane key="description" tab="题目详情" force-render>
                    <div class="statement-scroll">
                      <ProblemStatement
                        :statement-format="problem.statement_format"
                        :description="problem.description"
                        :input-desc="problem.input_desc"
                        :output-desc="problem.output_desc"
                        :hint="problem.hint"
                      />
                      <!-- 样例：外观对齐 md-editor-v3 默认代码块，不改动共享 MdViewer -->
                      <section v-if="problem.samples?.length" class="samples">
                        <h3 class="samples-title">样例</h3>
                        <div v-for="(s, i) in problem.samples" :key="i" class="sample-pair">
                          <div class="sample-block">
                            <div class="sample-head">
                              <span class="sample-label">输入 #{{ Number(i) + 1 }}</span>
                              <ATooltip title="复制">
                                <button
                                  type="button"
                                  class="sample-copy"
                                  @click="copyText(s.input_text)"
                                >
                                  <IconParkCopy />
                                </button>
                              </ATooltip>
                            </div>
                            <pre class="sample-body">{{ s.input_text }}</pre>
                          </div>
                          <div class="sample-block">
                            <div class="sample-head">
                              <span class="sample-label">输出 #{{ Number(i) + 1 }}</span>
                              <ATooltip title="复制">
                                <button
                                  type="button"
                                  class="sample-copy"
                                  @click="copyText(s.output_text)"
                                >
                                  <IconParkCopy />
                                </button>
                              </ATooltip>
                            </div>
                            <pre class="sample-body">{{ s.output_text }}</pre>
                          </div>
                        </div>
                      </section>
                    </div>
                  </ATabPane>

                  <ATabPane key="history" tab="提交历史">
                    <!-- 同 admin PageTable：表体滚动，表头 sticky，分页脚固定 -->
                    <div class="history-panel">
                      <div v-if="!userStore.isLogin" class="result-empty-state">
                        <div class="result-empty-title">登录后查看</div>
                        <div class="result-empty-desc">登录后可查看本题的提交历史</div>
                      </div>
                      <template v-else>
                        <div ref="historyBodyRef" class="history-body">
                          <ATable
                            size="small"
                            row-key="id"
                            table-layout="fixed"
                            :loading="historyLoading"
                            :columns="historyColumns"
                            :data-source="historyItems"
                            :pagination="false"
                            :sticky="historySticky"
                            :scroll="{ x: 920 }"
                            :locale="{ emptyText: '暂无提交记录' }"
                            :custom-row="
                              (record: any) => ({
                                style: { cursor: 'pointer' },
                                onClick: () => openHistoryItem(record),
                              })
                            "
                          >
                            <template #bodyCell="{ column, record }">
                              <template v-if="column.dataIndex === 'id'">
                                <AButton
                                  type="link"
                                  size="small"
                                  class="history-id-link"
                                  @click.stop="openHistoryItem(record)"
                                >
                                  {{ record.id }}
                                </AButton>
                              </template>
                              <template v-else-if="column.dataIndex === 'source'">
                                <ATag :color="record.source === 'contest' ? 'purple' : 'default'">
                                  {{ record.source === 'contest' ? '竞赛' : '题目' }}
                                </ATag>
                              </template>
                              <template v-else-if="column.dataIndex === 'submit_kind'">
                                <ATag :color="record.submit_kind === 'sample' ? 'cyan' : 'blue'">
                                  {{ submitKindLabel(record.submit_kind) }}
                                </ATag>
                              </template>
                              <template v-else-if="column.dataIndex === 'source_public'">
                                <ATag :color="record.source_public === '1' ? 'green' : 'default'">
                                  {{ record.source_public === '1' ? '公开' : '私密' }}
                                </ATag>
                              </template>
                              <template v-else-if="column.dataIndex === 'verdict'">
                                <ATag
                                  :color="
                                    verdictColor(normalizeVerdict(record.status, record.verdict))
                                  "
                                  style="cursor: pointer"
                                  @click.stop="openHistoryItem(record)"
                                >
                                  {{
                                    verdictLabel(normalizeVerdict(record.status, record.verdict))
                                  }}
                                </ATag>
                              </template>
                              <template v-else-if="column.dataIndex === 'time_ms'">
                                {{ record.time_ms != null ? `${record.time_ms} ms` : '-' }}
                              </template>
                              <template v-else-if="column.dataIndex === 'memory_kb'">
                                {{ record.memory_kb != null ? `${record.memory_kb} KB` : '-' }}
                              </template>
                              <template v-else-if="column.dataIndex === 'pass_count'">
                                {{ record.pass_count ?? 0 }}/{{ record.total_count ?? 0 }}
                              </template>
                              <template v-else-if="column.dataIndex === 'action'">
                                <AButton
                                  type="link"
                                  size="small"
                                  @click.stop="openHistoryItem(record)"
                                >
                                  详情
                                </AButton>
                              </template>
                            </template>
                          </ATable>
                        </div>
                        <div class="history-footer">
                          <APagination
                            v-model:current="historyPage"
                            v-model:page-size="historyPageSize"
                            size="small"
                            :total="historyTotal"
                            :show-size-changer="true"
                            :page-size-options="['10', '20', '50']"
                            :show-total="(t: number) => `共 ${t} 条`"
                            @change="onHistoryPageChange"
                            @show-size-change="onHistoryPageChange"
                          />
                        </div>
                      </template>
                    </div>
                  </ATabPane>

                  <ATabPane key="result" tab="评测结果">
                    <div class="result-scroll">
                      <!-- 空态 -->
                      <div v-if="!submission" class="result-empty-state">
                        <div class="result-empty-title">暂无评测结果</div>
                        <div class="result-empty-desc">提交代码后，结果将显示在这里</div>
                      </div>

                      <template v-else>
                        <!-- 主结果条：大号 verdict + 通过进度 -->
                        <div class="result-hero" :class="`tone-${verdictTone(currentVerdict)}`">
                          <AFlex align="center" justify="space-between" :gap="8">
                            <div>
                              <div class="result-hero-verdict">
                                {{ verdictLabel(currentVerdict) }}
                              </div>
                              <div class="result-hero-sub">
                                {{ submission.source === 'contest' ? '竞赛' : '题目' }} ·
                                {{ submission.submit_kind === 'sample' ? '样例测试' : '正式提交' }}
                                <template v-if="passProgress">
                                  · 通过 {{ passProgress.pass }} / {{ passProgress.total }} 个测点
                                </template>
                                <template v-else-if="isPending(submission)">
                                  · 评测进行中…</template
                                >
                              </div>
                            </div>
                            <ASpin v-if="resultLoading || isPending(submission)" />
                          </AFlex>
                        </div>

                        <!-- 指标卡片：时间 / 内存 / 语言 / 编号 -->
                        <div class="result-metrics">
                          <div class="metric">
                            <div class="metric-label">运行时间</div>
                            <div class="metric-value">
                              {{ submission.time_ms != null ? `${submission.time_ms} ms` : '-' }}
                            </div>
                          </div>
                          <div class="metric">
                            <div class="metric-label">内存消耗</div>
                            <div class="metric-value">
                              {{
                                submission.memory_kb != null ? `${submission.memory_kb} KB` : '-'
                              }}
                            </div>
                          </div>
                          <div class="metric">
                            <div class="metric-label">来源</div>
                            <div class="metric-value">
                              {{ submission.source === 'contest' ? '竞赛' : '题目' }}
                            </div>
                          </div>
                          <div class="metric">
                            <div class="metric-label">类型</div>
                            <div class="metric-value">
                              {{ submission.submit_kind === 'sample' ? '测试' : '正式' }}
                            </div>
                          </div>
                          <div class="metric">
                            <div class="metric-label">语言</div>
                            <div class="metric-value">{{ submission.language || '-' }}</div>
                          </div>
                          <div class="metric">
                            <div class="metric-label">提交编号</div>
                            <div class="metric-value">#{{ submission.id }}</div>
                          </div>
                        </div>

                        <!-- 测点统计 -->
                        <section v-if="caseStats.length" class="result-section">
                          <h4 class="result-section-title">测点统计</h4>
                          <AFlex :gap="8" wrap="wrap">
                            <ATag
                              v-for="s in caseStats"
                              :key="s.verdict"
                              :color="verdictColor(s.verdict)"
                            >
                              {{ verdictLabel(s.verdict) }} ×{{ s.count }}
                            </ATag>
                          </AFlex>
                        </section>
                        <section v-else-if="isPending(submission)" class="result-section">
                          <div class="result-empty">测点结果生成中…</div>
                        </section>

                        <!-- 编译 / 评测附加信息 -->
                        <section v-if="submission.judge_message" class="result-section">
                          <h4 class="result-section-title">评测信息</h4>
                          <pre class="result-msg">{{ submission.judge_message }}</pre>
                        </section>

                        <!-- 本人提交源码：可复制 / 回填编辑器 -->
                        <section v-if="submission.source_code" class="result-section">
                          <AFlex
                            align="center"
                            justify="space-between"
                            :gap="8"
                            class="result-code-head"
                          >
                            <h4 class="result-section-title result-section-title-inline">
                              提交代码
                            </h4>
                            <ASpace :size="4">
                              <ATag :color="submission.source_public === '1' ? 'green' : 'default'">
                                {{ submission.source_public === '1' ? '源码公开' : '源码私密' }}
                              </ATag>
                              <ATooltip title="复制">
                                <AButton
                                  type="text"
                                  size="small"
                                  @click="copyText(submission.source_code)"
                                >
                                  <template #icon><IconParkCopy /></template>
                                </AButton>
                              </ATooltip>
                              <ATooltip title="加载到编辑器">
                                <AButton type="text" size="small" @click="applySubmissionCode">
                                  <template #icon><IconParkCode /></template>
                                </AButton>
                              </ATooltip>
                            </ASpace>
                          </AFlex>
                          <div class="result-code-viewer">
                            <CodeEditor
                              :model-value="submission.source_code"
                              :language="submission.language || 'cpp'"
                              readonly
                              bordered
                              theme="vs-dark"
                            />
                          </div>
                        </section>
                      </template>
                    </div>
                  </ATabPane>
                </ATabs>
              </ACard>
            </ASplitterPanel>

            <!-- 右栏：仅代码编辑器 -->
            <ASplitterPanel>
              <ACard variant="borderless" class="pane-card">
                <AFlex vertical class="editor-pane">
                  <AFlex align="center" justify="space-between" :gap="8" class="editor-toolbar">
                    <ASpace :size="8">
                      <ASelect
                        v-model:value="language"
                        :options="languageOptions"
                        size="small"
                        class="lang-select"
                        @change="onLanguageChange"
                        placeholder="请选择语言"
                      />
                      <ATooltip
                        v-if="!contestId"
                        title="练习正式提交可公开源码；样例测试和竞赛提交始终私密"
                        placement="bottomLeft"
                        :get-popup-container="tipPopupContainer"
                      >
                        <ACheckbox v-model:checked="sourcePublic">公开源码</ACheckbox>
                      </ATooltip>
                    </ASpace>
                    <ASpace :size="6">
                      <ATooltip
                        title="重置"
                        placement="topLeft"
                        :get-popup-container="tipPopupContainer"
                      >
                        <AButton type="text" size="small" @click="onReset">
                          <template #icon><IconParkRefresh /></template>
                        </AButton>
                      </ATooltip>
                      <ATooltip
                        title="复制"
                        placement="topLeft"
                        :get-popup-container="tipPopupContainer"
                      >
                        <AButton type="text" size="small" @click="copyText(sourceCode)">
                          <template #icon><IconParkCopy /></template>
                        </AButton>
                      </ATooltip>
                      <ATooltip
                        v-if="allowSample"
                        title="测试提交（仅样例）"
                        placement="topLeft"
                        :get-popup-container="tipPopupContainer"
                      >
                        <AButton
                          type="text"
                          size="small"
                          :loading="submittingKind === 'sample'"
                          :disabled="submitting && submittingKind !== 'sample'"
                          @click="onSubmit('sample')"
                        >
                          <template #icon><IconParkPlay /></template>
                        </AButton>
                      </ATooltip>
                      <ATooltip
                        title="正式提交（全部测例）"
                        placement="topLeft"
                        :get-popup-container="tipPopupContainer"
                      >
                        <AButton
                          type="text"
                          size="small"
                          :loading="submittingKind === 'formal'"
                          :disabled="submitting && submittingKind !== 'formal'"
                          @click="onSubmit('formal')"
                        >
                          <template #icon><IconParkSend /></template>
                        </AButton>
                      </ATooltip>
                    </ASpace>
                  </AFlex>
                  <div class="editor-body">
                    <CodeEditor v-model="sourceCode" :language="language" />
                  </div>
                </AFlex>
              </ACard>
            </ASplitterPanel>
          </ASplitter>
        </ASpin>
      </ALayoutContent>
    </ALayout>

    <!-- 提交历史详情弹窗：结果 / 错误信息 / 源码 -->
    <AModal
      v-model:open="historyDetailOpen"
      title="提交详情"
      width="720px"
      destroy-on-hidden
      :footer="null"
      :styles="{ body: { maxHeight: 'calc(100dvh - 160px)', overflowY: 'auto' } }"
      centered
    >
      <ASpin :spinning="historyDetailLoading">
        <template v-if="historyDetail">
          <ADescriptions bordered size="small" :column="2" class="history-desc">
            <ADescriptionsItem label="ID">{{ historyDetail.id }}</ADescriptionsItem>
            <ADescriptionsItem label="来源">
              {{ historyDetail.source === 'contest' ? '竞赛提交' : '题目提交' }}
              <template v-if="historyDetail.source === 'contest' && historyDetail.contest_title">
                · {{ historyDetail.contest_title }}
              </template>
            </ADescriptionsItem>
            <ADescriptionsItem label="类型">
              {{ historyDetail.submit_kind === 'sample' ? '测试' : '正式' }}
            </ADescriptionsItem>
            <ADescriptionsItem label="语言">{{ historyDetail.language || '-' }}</ADescriptionsItem>
            <ADescriptionsItem label="源码">
              <ATag :color="historyDetail.source_public === '1' ? 'green' : 'default'">
                {{ historyDetail.source_public === '1' ? '公开' : '私密' }}
              </ATag>
            </ADescriptionsItem>
            <ADescriptionsItem label="结果">
              <ATag
                :color="verdictColor(normalizeVerdict(historyDetail.status, historyDetail.verdict))"
              >
                {{ verdictLabel(normalizeVerdict(historyDetail.status, historyDetail.verdict)) }}
              </ATag>
            </ADescriptionsItem>
            <ADescriptionsItem label="通过">
              {{ historyDetail.pass_count ?? 0 }}/{{ historyDetail.total_count ?? 0 }}
            </ADescriptionsItem>
            <ADescriptionsItem label="时间">
              {{ historyDetail.time_ms != null ? `${historyDetail.time_ms} ms` : '-' }}
            </ADescriptionsItem>
            <ADescriptionsItem label="内存">
              {{ historyDetail.memory_kb != null ? `${historyDetail.memory_kb} KB` : '-' }}
            </ADescriptionsItem>
            <ADescriptionsItem v-if="historyDetail.created_at" label="提交时间" :span="2">
              {{ historyDetail.created_at }}
            </ADescriptionsItem>
          </ADescriptions>

          <div v-if="historyDetailStats.length" class="drawer-block">
            <div class="drawer-block-title">测点统计</div>
            <AFlex :gap="8" wrap="wrap">
              <ATag
                v-for="s in historyDetailStats"
                :key="s.verdict"
                :color="verdictColor(s.verdict)"
              >
                {{ verdictLabel(s.verdict) }} ×{{ s.count }}
              </ATag>
            </AFlex>
          </div>

          <div class="drawer-block">
            <div class="drawer-block-title">评测信息</div>
            <pre v-if="historyDetail.judge_message" class="result-msg">{{
              historyDetail.judge_message
            }}</pre>
            <div v-else class="result-empty">暂无评测信息</div>
          </div>

          <div class="drawer-block">
            <AFlex align="center" justify="space-between" class="drawer-block-head">
              <div class="drawer-block-title drawer-block-title-inline">提交代码</div>
              <ASpace :size="4">
                <ATooltip title="复制">
                  <AButton
                    type="text"
                    size="small"
                    :disabled="!historyDetail.source_code"
                    @click="copyText(historyDetail.source_code)"
                  >
                    <template #icon><IconParkCopy /></template>
                  </AButton>
                </ATooltip>
                <ATooltip title="加载到编辑器">
                  <AButton
                    type="text"
                    size="small"
                    :disabled="!historyDetail.source_code"
                    @click="applyHistoryCodeAndClose"
                  >
                    <template #icon><IconParkCode /></template>
                  </AButton>
                </ATooltip>
              </ASpace>
            </AFlex>
            <div v-if="historyDetail.source_code" class="result-code-viewer">
              <CodeEditor
                :model-value="historyDetail.source_code"
                :language="historyDetail.language || 'cpp'"
                readonly
                bordered
                theme="vs-dark"
              />
            </div>
            <div v-else class="result-empty">暂无源码</div>
          </div>
        </template>
      </ASpin>
    </AModal>
  </AConfigProvider>
</template>

<style scoped>
/* 布局骨架：锁屏高度 + 各栏内部滚动；灰底白卡（同 admin） */
.workbench {
  height: 100dvh;
  overflow: hidden;
}
.topbar {
  height: 48px;
  line-height: 48px;
  padding-inline: 12px;
  background: #fff;
  border-bottom: 1px solid #f0f0f0;
}
.topbar-inner {
  height: 100%;
}
.topbar-brand {
  flex-shrink: 0;
  min-width: 0;
  max-width: 42%;
}
.topbar-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.pid,
.title {
  margin: 0;
  line-height: 22px;
}
.pid {
  font-size: 12px;
  flex-shrink: 0;
}
.title {
  min-width: 0;
  font-size: 16px;
}
.meta {
  min-width: 0;
  overflow: hidden;
}
.workbench-body {
  min-height: 0;
  background: #f0f2f5;
}
.body-spin,
.body-spin :deep(.ant-spin-container) {
  height: 100%;
}
.splitter {
  height: 100%;
}
.pane-card {
  height: 100%;
  overflow: hidden;
  background: #fff;
}
.pane-card :deep(.ant-card-body) {
  height: 100%;
  padding: 0;
  overflow: hidden;
  background: #fff;
}
/*
 * 左栏 Tabs 撑满白卡：antdv-next 用 ant-tabs-body-holder（不是 content-holder）。
 * 必须 min-height:0 + overflow:hidden，否则内容撑破卡片露出灰底。
 */
.left-tabs {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #fff;
}
.left-tabs :deep(.ant-tabs-nav) {
  margin: 0;
  padding: 0 12px;
  flex-shrink: 0;
}
.left-tabs :deep(.ant-tabs-body-holder) {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
}
.left-tabs :deep(.ant-tabs-body),
.left-tabs :deep(.ant-tabs-content),
.left-tabs :deep(.ant-tabs-tabpane) {
  height: 100%;
  min-height: 0;
}
.statement-scroll,
.result-scroll {
  height: 100%;
  overflow: auto;
  padding: 16px 20px 48px;
  background: #fff;
  box-sizing: border-box;
}
/* 历史表：高度撑满；仅表体滚动；表头 sticky；分页固定在底部 */
.history-panel {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  padding: 12px 12px 16px;
  background: #fff;
}
.history-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
}
.history-footer {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}
.history-id-link {
  padding: 0;
  height: auto;
}
.history-desc {
  margin-bottom: 16px;
}
.drawer-block {
  margin-top: 16px;
}
.drawer-block-title {
  margin-bottom: 8px;
  font-size: 14px;
  font-weight: 600;
  color: #262626;
}
.drawer-block-title-inline {
  margin-bottom: 0;
}
.drawer-block-head {
  margin-bottom: 8px;
}
/*
 * 修复窄分栏下 md-editor 代码块渲染异常（不改共享 MdViewer）：
 * 1. sticky 顶栏取消，避免叠字；
 * 2. 仅在行内容上禁止 soft-wrap + 横向滚动。
 * 注意：外层 code 必须保持库默认 white-space:normal，
 * 否则行容器之间的空白文本节点会被渲染成「双倍行距」。
 */
.statement-scroll :deep(.md-editor-code .md-editor-code-head) {
  position: static;
}
.statement-scroll :deep(.md-editor-code pre) {
  overflow-x: auto;
}
.statement-scroll :deep(.md-editor-code-line-content) {
  white-space: pre !important;
  overflow-wrap: normal !important;
  word-break: normal !important;
}
/* 样例标题对齐 ProblemStatement / md-editor h3 */
.samples-title {
  margin: 1.4em 0 0.8em;
  font-size: 1.25em;
  font-weight: 700;
  color: #3f4a54;
}
.sample-pair {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 20px;
}
/* 对齐 md-editor-v3 default 主题代码块：#282c34 底 + #a9b7c6 字 + 32px 顶栏 */
.sample-block {
  overflow: hidden;
  color: #a9b7c6;
  background: #282c34;
  font-size: 12px;
  /* 对齐 md-editor-v3 default 主题 --md-theme-radius-m */
  border-radius: 5px;
}
.sample-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 32px;
  padding: 0 12px;
  background: #282c34;
}
.sample-label {
  line-height: 32px;
  font-size: 12px;
  color: #a9b7c6;
}
.sample-copy {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  background: transparent;
  color: #a9b7c6;
  cursor: pointer;
  line-height: 1;
}
.sample-copy:hover {
  color: #61aeee;
}
.sample-body {
  margin: 0;
  padding: 1em;
  overflow: auto;
  font-family: source-code-pro, Menlo, Monaco, Consolas, 'Courier New', monospace;
  font-size: 14px;
  line-height: 1.6;
  color: #a9b7c6;
  background: #282c34;
  white-space: pre-wrap;
  word-break: break-word;
}
.editor-pane {
  height: 100%;
}
.editor-toolbar {
  padding: 6px 10px;
  border-bottom: 1px solid #f0f0f0;
  flex-shrink: 0;
}
.lang-select {
  width: 110px;
}
.editor-body {
  flex: 1;
  min-height: 0;
}
.result-empty-state {
  padding: 48px 12px;
  text-align: center;
}
.result-empty-title {
  font-size: 16px;
  font-weight: 600;
  color: #262626;
}
.result-empty-desc {
  margin-top: 8px;
  font-size: 13px;
  color: #8c8c8c;
}
.result-hero {
  padding: 16px 18px;
  background: #fafafa;
  margin-bottom: 16px;
}
.result-hero-verdict {
  font-size: 22px;
  font-weight: 700;
  line-height: 1.3;
  color: #262626;
}
.result-hero-sub {
  margin-top: 6px;
  font-size: 13px;
  color: #595959;
}
.result-hero.tone-ac {
  background: #f6ffed;
}
.result-hero.tone-ac .result-hero-verdict {
  color: #389e0d;
}
.result-hero.tone-wa {
  background: #fff2f0;
}
.result-hero.tone-wa .result-hero-verdict {
  color: #cf1322;
}
.result-hero.tone-tle,
.result-hero.tone-mle {
  background: #fff7e6;
}
.result-hero.tone-tle .result-hero-verdict,
.result-hero.tone-mle .result-hero-verdict {
  color: #d46b08;
}
.result-hero.tone-re {
  background: #fff2e8;
}
.result-hero.tone-re .result-hero-verdict {
  color: #d4380d;
}
.result-hero.tone-ce {
  background: #f9f0ff;
}
.result-hero.tone-ce .result-hero-verdict {
  color: #531dab;
}
.result-hero.tone-pending {
  background: #e6f4ff;
}
.result-hero.tone-pending .result-hero-verdict {
  color: #0958d9;
}
.result-metrics {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 20px;
}
.metric {
  padding: 12px 14px;
  background: #fafafa;
  border: 1px solid #f0f0f0;
}
.metric-label {
  font-size: 12px;
  color: #8c8c8c;
}
.metric-value {
  margin-top: 4px;
  font-size: 15px;
  font-weight: 600;
  color: #262626;
  word-break: break-all;
}
.result-section {
  margin-bottom: 20px;
}
.result-section-title {
  margin: 0 0 10px;
  font-size: 14px;
  font-weight: 600;
  color: #262626;
}
.result-section-title-inline {
  margin: 0;
}
.result-code-head {
  margin-bottom: 10px;
}
.result-code-viewer {
  height: clamp(240px, 40vh, 360px);
  min-height: 0;
  overflow: hidden;
}
.result-empty {
  color: #8c8c8c;
  font-size: 13px;
  padding: 4px 0;
}
.result-msg {
  margin: 0;
  padding: 12px 14px;
  background: #fafafa;
  border: 1px solid #f0f0f0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.6;
  color: #595959;
}
</style>
