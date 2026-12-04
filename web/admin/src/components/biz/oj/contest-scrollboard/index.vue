<script setup lang="ts">
/**
 * ACM 滚榜播放：从封榜快照出发，按 AC 时间线揭晓并重排。
 * variant=modal 用于编辑页弹窗；variant=page 用于投屏整页。
 */
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import ContestRankBoard, {
  type RankBoardCell,
  type RankBoardRow,
} from '@/components/biz/oj/contest-rank-board/index.vue'

type ScrollEvent = {
  user_id: string
  nickname?: string
  label: string
  accepted_at: string
}

const props = withDefaults(
  defineProps<{
    /** modal 时由 open 控制；page 时挂载即加载 */
    open?: boolean
    variant?: 'modal' | 'page'
    loadData: () => Promise<{
      problem_labels?: string[]
      freeze_at?: string
      mode?: string
      frozen_items?: RankBoardRow[]
      final_items?: RankBoardRow[]
      events?: ScrollEvent[]
    }>
    startAt?: string
    intervalMs?: number
    /** 投屏页附加工具栏插槽旁的操作（如浏览器全屏）由父级传入可不需要 */
    title?: string
  }>(),
  {
    open: false,
    variant: 'modal',
    startAt: '',
    intervalMs: 1200,
    title: '',
  },
)

const emit = defineEmits<{
  'update:open': [boolean]
  'load-error': [message: string]
}>()

const loading = ref(false)
const playing = ref(false)
const labels = ref<string[]>([])
const freezeAt = ref('')
const boardRows = ref<RankBoardRow[]>([])
const frozenSnapshot = ref<RankBoardRow[]>([])
const finalByUser = ref<Map<string, RankBoardRow>>(new Map())
const events = ref<ScrollEvent[]>([])
const cursor = ref(0)
const highlightUserId = ref('')
const highlightLabel = ref('')
let timer: ReturnType<typeof setInterval> | null = null

const progressText = computed(() => `${cursor.value}/${events.value.length}`)
const isPage = computed(() => props.variant === 'page')

function cloneRows(rows: RankBoardRow[]): RankBoardRow[] {
  return (rows || []).map((r) => ({
    ...r,
    cells: (r.cells || []).map((c) => ({ ...c })),
  }))
}

/** 从格子重算 ACM 解题数与罚时，与后端 BuildContestRank 汇总对齐。 */
function recomputeAcmRow(row: RankBoardRow) {
  let solved = 0
  let penalty = 0
  for (const cell of row.cells || []) {
    if (String(cell.verdict || '') === 'AC' || Number(cell.score) === 1) {
      solved += 1
      penalty += Number(cell.penalty) || 0
    }
  }
  row.solved = String(solved)
  row.penalty = String(penalty)
}

function sortAcmBoard(rows: RankBoardRow[]) {
  rows.sort((a, b) => {
    const sa = Number(a.solved) || 0
    const sb = Number(b.solved) || 0
    if (sa !== sb) return sb - sa
    const pa = Number(a.penalty) || 0
    const pb = Number(b.penalty) || 0
    if (pa !== pb) return pa - pb
    return String(a.user_id || '').localeCompare(String(b.user_id || ''))
  })
  rows.forEach((r, i) => {
    r.rank = String(i + 1)
  })
}

function findCell(row: RankBoardRow | undefined, label: string): RankBoardCell | undefined {
  return (row?.cells || []).find((c) => c.label === label)
}

function applyEvent(ev: ScrollEvent) {
  // 1. 定位当前板与终榜对应行
  let row = boardRows.value.find((r) => String(r.user_id) === String(ev.user_id))
  const finalRow = finalByUser.value.get(String(ev.user_id))
  const finalCell = findCell(finalRow, ev.label)
  if (!finalCell) return

  // 2. 若封榜板尚无该选手，从终榜行骨架拷入（题格先空，再写本题）
  if (!row && finalRow) {
    row = {
      ...finalRow,
      cells: (labels.value || []).map((lb) => {
        if (lb === ev.label) return { ...finalCell }
        return {
          label: lb,
          score: '0',
          attempts: '0',
          penalty: '0',
          accepted_at: '',
          verdict: '',
          first_blood: '0',
        }
      }),
      solved: '0',
      penalty: '0',
    }
    boardRows.value.push(row)
  }
  if (!row) return

  // 3. 用终榜 cell 替换并重算排序
  const cells = row.cells ? [...row.cells] : []
  const idx = cells.findIndex((c) => c.label === ev.label)
  if (idx >= 0) cells[idx] = { ...finalCell }
  else cells.push({ ...finalCell })
  row.cells = cells
  recomputeAcmRow(row)
  sortAcmBoard(boardRows.value)
  boardRows.value = [...boardRows.value]
  highlightUserId.value = String(ev.user_id)
  highlightLabel.value = ev.label
}

function clearTimer() {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

function stopPlayback(jumpFinal = false) {
  clearTimer()
  playing.value = false
  if (jumpFinal) {
    boardRows.value = cloneRows([...finalByUser.value.values()])
    sortAcmBoard(boardRows.value)
    cursor.value = events.value.length
    highlightUserId.value = ''
    highlightLabel.value = ''
  }
}

function stepOnce() {
  if (cursor.value >= events.value.length) {
    stopPlayback(true)
    return
  }
  applyEvent(events.value[cursor.value])
  cursor.value += 1
  if (cursor.value >= events.value.length) {
    stopPlayback(false)
    highlightUserId.value = ''
    highlightLabel.value = ''
  }
}

function togglePlay() {
  if (playing.value) {
    clearTimer()
    playing.value = false
    return
  }
  if (cursor.value >= events.value.length) {
    resetToFrozen()
  }
  playing.value = true
  timer = setInterval(() => {
    stepOnce()
    if (cursor.value >= events.value.length) {
      clearTimer()
      playing.value = false
    }
  }, props.intervalMs)
}

function resetToFrozen() {
  clearTimer()
  playing.value = false
  cursor.value = 0
  highlightUserId.value = ''
  highlightLabel.value = ''
  boardRows.value = cloneRows(frozenSnapshot.value)
  sortAcmBoard(boardRows.value)
}

async function bootstrap() {
  loading.value = true
  stopPlayback(false)
  try {
    const data = await props.loadData()
    labels.value = data.problem_labels || []
    freezeAt.value = data.freeze_at || ''
    events.value = data.events || []
    const finals = cloneRows(data.final_items || [])
    const map = new Map<string, RankBoardRow>()
    for (const r of finals) map.set(String(r.user_id), r)
    finalByUser.value = map
    frozenSnapshot.value = cloneRows(data.frozen_items || [])
    boardRows.value = cloneRows(frozenSnapshot.value)
    sortAcmBoard(boardRows.value)
    cursor.value = 0
    highlightUserId.value = ''
    highlightLabel.value = ''
  } catch (e: unknown) {
    const err = e as { message?: string }
    const msg = err.message || '加载滚榜数据失败'
    message.error(msg)
    emit('load-error', msg)
    if (!isPage.value) emit('update:open', false)
  } finally {
    loading.value = false
  }
}

function close() {
  stopPlayback(false)
  emit('update:open', false)
}

watch(
  () => props.open,
  (v) => {
    if (isPage.value) return
    if (v) void bootstrap()
    else stopPlayback(false)
  },
)

onMounted(() => {
  if (isPage.value) void bootstrap()
})

onBeforeUnmount(() => clearTimer())
</script>

<template>
  <AModal
    v-if="!isPage"
    :open="open"
    title="滚榜"
    width="96vw"
    :footer="null"
    destroy-on-hidden
    centered
    wrap-class-name="contest-scrollboard-modal"
    @cancel="close"
  >
    <div class="scroll-toolbar">
      <ASpace wrap>
        <ATag v-if="freezeAt">封榜于 {{ freezeAt }}</ATag>
        <ATag>进度 {{ progressText }}</ATag>
        <AButton type="primary" :disabled="loading" @click="togglePlay">
          {{ playing ? '暂停' : '播放' }}
        </AButton>
        <AButton :disabled="loading || playing" @click="stepOnce">下一步</AButton>
        <AButton :disabled="loading" @click="stopPlayback(true)">结束回终榜</AButton>
        <AButton :disabled="loading" @click="close">关闭</AButton>
      </ASpace>
    </div>
    <ContestRankBoard
      mode="acm"
      :labels="labels"
      :rows="boardRows"
      :loading="loading"
      :start-at="startAt"
      :highlight-user-id="highlightUserId"
      :highlight-label="highlightLabel"
      scroll-x="max-content"
      bordered
    />
  </AModal>

  <div v-else class="scroll-page">
    <div class="scroll-page-bar">
      <div class="scroll-page-title">
        <span v-if="title" class="title-text">{{ title }}</span>
        <ATag v-if="freezeAt">封榜于 {{ freezeAt }}</ATag>
        <ATag>进度 {{ progressText }}</ATag>
      </div>
      <ASpace wrap>
        <slot name="extra" />
        <AButton type="primary" :disabled="loading" @click="togglePlay">
          {{ playing ? '暂停' : '播放' }}
        </AButton>
        <AButton :disabled="loading || playing" @click="stepOnce">下一步</AButton>
        <AButton :disabled="loading" @click="stopPlayback(true)">结束回终榜</AButton>
        <AButton :disabled="loading" @click="resetToFrozen">重置</AButton>
      </ASpace>
    </div>
    <div class="scroll-page-body">
      <ContestRankBoard
        mode="acm"
        :labels="labels"
        :rows="boardRows"
        :loading="loading"
        :start-at="startAt"
        :highlight-user-id="highlightUserId"
        :highlight-label="highlightLabel"
        scroll-x="max-content"
        bordered
      />
    </div>
  </div>
</template>

<style scoped>
.scroll-toolbar {
  margin-bottom: 12px;
}
.scroll-page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  min-height: 0;
  background: #fff;
  padding: 12px 16px;
  box-sizing: border-box;
}
.scroll-page-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-shrink: 0;
}
.scroll-page-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.title-text {
  font-size: 18px;
  font-weight: 600;
  margin-inline-end: 4px;
}
.scroll-page-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
}
</style>

<style>
.contest-scrollboard-modal .ant-modal-body {
  max-height: 80vh;
  overflow: auto;
}
</style>
