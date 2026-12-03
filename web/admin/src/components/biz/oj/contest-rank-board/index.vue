<script setup lang="ts">
/**
 * 常规赛制榜单：ACM 用 +/+/n+用时与底色；OI/IOI/作业用分值格。基于 ATable，风格贴合 Ant Design。
 */
import dayjs from 'dayjs'
import { computed } from 'vue'

export type RankBoardCell = {
  label: string
  score?: string | number
  attempts?: string | number
  penalty?: string | number
  accepted_at?: string
  verdict?: string
  first_blood?: string
}

export type RankBoardRow = {
  rank?: string
  user_id?: string
  nickname?: string
  username?: string
  solved?: string | number
  penalty?: string | number
  score?: string | number
  cells?: RankBoardCell[]
  [key: string]: unknown
}

type CellView = {
  kind: 'empty' | 'ac' | 'fb' | 'fail' | 'full' | 'partial' | 'zero'
  primary: string
  secondary: string
}

const props = withDefaults(
  defineProps<{
    mode: string
    labels: string[]
    rows: RankBoardRow[]
    loading?: boolean
    startAt?: string
    /** 题号 → 满分，分制赛用于区分满分/部分分 */
    labelScores?: Record<string, number>
    scrollX?: number | string
    bordered?: boolean
    /** 滚榜高亮：当前揭晓选手 */
    highlightUserId?: string
    /** 滚榜高亮：当前揭晓题号 */
    highlightLabel?: string
  }>(),
  {
    loading: false,
    startAt: '',
    labelScores: () => ({}),
    scrollX: 720,
    bordered: false,
    highlightUserId: '',
    highlightLabel: '',
  },
)

function isAcm(mode: string) {
  return mode === 'acm'
}

function formatHmm(totalMins: number) {
  const m = Math.max(0, Math.floor(totalMins))
  const hh = String(Math.floor(m / 60)).padStart(2, '0')
  const mm = String(m % 60).padStart(2, '0')
  return `${hh}:${mm}`
}

function acmSolveMinutes(acceptedAt: string, startAt: string) {
  if (!acceptedAt || !startAt) return -1
  const mins = dayjs(acceptedAt).diff(dayjs(startAt), 'minute')
  return Number.isFinite(mins) ? mins : -1
}

/** 将接口 cell 转成展示态 */
function toCellView(cell: RankBoardCell | undefined, mode: string): CellView {
  if (!cell) {
    return { kind: 'empty', primary: '', secondary: '' }
  }
  const verdict = String(cell.verdict || '').trim()
  const attempts = Number(cell.attempts) || 0
  const score = Number(cell.score) || 0
  const firstBlood = String(cell.first_blood || '') === '1'
  const full = Number(props.labelScores?.[cell.label]) || 0

  if (isAcm(mode)) {
    // 1. ACM：AC → +/+/n + 用时；未过 → -n；无提交空白
    if (verdict === 'AC') {
      const fails = Math.max(0, attempts - 1)
      const primary = fails > 0 ? `+${fails}` : '+'
      const mins = acmSolveMinutes(String(cell.accepted_at || ''), props.startAt)
      return {
        kind: firstBlood ? 'fb' : 'ac',
        primary,
        secondary: mins >= 0 ? formatHmm(mins) : '',
      }
    }
    if (attempts > 0) {
      return { kind: 'fail', primary: `-${attempts}`, secondary: '' }
    }
    if (verdict) {
      return { kind: 'fail', primary: verdict, secondary: '' }
    }
    return { kind: 'empty', primary: '', secondary: '' }
  }

  // 2. 分制：显示分数；按满分/部分/零区分底色
  if (!verdict && score <= 0 && attempts <= 0) {
    return { kind: 'empty', primary: '', secondary: '' }
  }
  if (verdict === 'AC' || (full > 0 && score >= full)) {
    return { kind: 'full', primary: String(score), secondary: '' }
  }
  if (score > 0) {
    return { kind: 'partial', primary: String(score), secondary: '' }
  }
  return { kind: 'zero', primary: '0', secondary: '' }
}

const tableRows = computed(() => {
  return (props.rows || []).map((row) => {
    const mapped: RankBoardRow = { ...row }
    for (const cell of row.cells || []) {
      mapped[`cell_${cell.label}`] = toCellView(cell, props.mode)
    }
    for (const lb of props.labels || []) {
      if (mapped[`cell_${lb}`] == null) {
        mapped[`cell_${lb}`] = toCellView(undefined, props.mode)
      }
    }
    return mapped
  })
})

const columns = computed(() => {
  const base = isAcm(props.mode)
    ? [
        { title: '#', dataIndex: 'rank', width: 56, align: 'center' as const },
        { title: '选手', dataIndex: 'nickname', width: 140 },
        { title: '=', dataIndex: 'solved', width: 56, align: 'center' as const },
        { title: '罚时', dataIndex: 'penalty', width: 80, align: 'center' as const },
      ]
    : [
        { title: '#', dataIndex: 'rank', width: 56, align: 'center' as const },
        { title: '选手', dataIndex: 'nickname', width: 140 },
        { title: '总分', dataIndex: 'score', width: 80, align: 'center' as const },
      ]
  return [
    ...base,
    ...(props.labels || []).map((lb) => ({
      title: lb,
      dataIndex: `cell_${lb}`,
      width: 72,
      align: 'center' as const,
    })),
  ]
})

function isProblemCol(dataIndex: unknown) {
  return typeof dataIndex === 'string' && dataIndex.startsWith('cell_')
}

function cellOf(record: RankBoardRow, dataIndex: unknown): CellView {
  if (!isProblemCol(dataIndex)) {
    return { kind: 'empty', primary: '', secondary: '' }
  }
  return (record[dataIndex as string] as CellView) || { kind: 'empty', primary: '', secondary: '' }
}

function labelFromDataIndex(dataIndex: unknown) {
  if (typeof dataIndex !== 'string' || !dataIndex.startsWith('cell_')) return ''
  return dataIndex.slice(5)
}

function isHighlightCell(record: RankBoardRow, dataIndex: unknown) {
  if (!props.highlightUserId || !props.highlightLabel) return false
  return (
    String(record.user_id || '') === props.highlightUserId &&
    labelFromDataIndex(dataIndex) === props.highlightLabel
  )
}

function customRow(record: RankBoardRow) {
  const hit = props.highlightUserId && String(record.user_id || '') === props.highlightUserId
  return { class: hit ? 'is-highlight-row' : undefined }
}
</script>

<template>
  <ATable
    class="contest-rank-board"
    :columns="columns"
    :data-source="tableRows"
    :loading="loading"
    row-key="user_id"
    size="small"
    :bordered="bordered"
    :pagination="false"
    :scroll="{ x: scrollX }"
    :custom-row="customRow"
  >
    <template #bodyCell="{ column, record, text }">
      <template v-if="isProblemCol(column.dataIndex)">
        <!-- 底色画在内部块上，不依赖 customCell（antdv-next 未挂到 td） -->
        <div
          class="rank-cell"
          :class="[
            `is-${cellOf(record, column.dataIndex).kind}`,
            { 'is-reveal': isHighlightCell(record, column.dataIndex) },
          ]"
        >
          <template v-if="cellOf(record, column.dataIndex).kind !== 'empty'">
            <div class="rank-cell-primary">{{ cellOf(record, column.dataIndex).primary }}</div>
            <div
              v-if="cellOf(record, column.dataIndex).secondary"
              class="rank-cell-secondary"
            >
              {{ cellOf(record, column.dataIndex).secondary }}
            </div>
          </template>
        </div>
      </template>
      <template v-else-if="column.dataIndex === 'nickname'">
        {{ record.nickname || record.username || '-' }}
      </template>
      <template v-else>
        {{ text }}
      </template>
    </template>
  </ATable>
</template>

<style scoped lang="less">
.contest-rank-board {
  :deep(.ant-table-thead > tr > th) {
    text-align: center;
  }

  /* 题格列去掉默认 padding，让色块铺满单元格 */
  :deep(.ant-table-tbody > tr > td) {
    &:has(.rank-cell) {
      padding: 0 !important;
    }
  }
}

.rank-cell {
  min-height: 44px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 4px 2px;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  box-sizing: border-box;
}

.rank-cell-primary {
  font-size: 13px;
  font-weight: 600;
}

.rank-cell-secondary {
  margin-top: 2px;
  font-size: 11px;
  opacity: 0.9;
}

.is-ac {
  background: var(--ant-color-success-bg, #f6ffed);
  color: var(--ant-color-success, #52c41a);
}

.is-fb {
  background: var(--ant-color-success, #52c41a);
  color: #fff;
}

.is-fail {
  background: var(--ant-color-error-bg, #fff2f0);
  color: var(--ant-color-error, #ff4d4f);
}

.is-full {
  background: var(--ant-color-success-bg, #f6ffed);
  color: var(--ant-color-success, #52c41a);
}

.is-partial {
  background: var(--ant-color-warning-bg, #fffbe6);
  color: var(--ant-color-text, rgba(0, 0, 0, 0.88));
}

.is-zero {
  background: var(--ant-color-fill-tertiary, #f5f5f5);
  color: var(--ant-color-text-secondary, rgba(0, 0, 0, 0.45));
}

.is-empty {
  background: transparent;
}

.is-reveal {
  outline: 2px solid var(--ant-color-primary, #1677ff);
  outline-offset: -2px;
  animation: rank-reveal-flash 0.8s ease;
}

:deep(.is-highlight-row) > td {
  background: var(--ant-color-primary-bg, #e6f4ff) !important;
}

@keyframes rank-reveal-flash {
  from {
    box-shadow: inset 0 0 0 2px var(--ant-color-primary, #1677ff);
  }
  to {
    box-shadow: none;
  }
}
</style>
