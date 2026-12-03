<script setup lang="ts">
/**
 * 用户主页贡献热力图：近 12 个自然月按月分块，横向铺满宽度。
 */
import { message } from 'antdv-next'
import dayjs from 'dayjs'
import { computed, onMounted, ref, watch } from 'vue'

import { getSubmissionCalendar } from '@/api/biz/oj'

const props = defineProps<{ userId: string }>()

type DayCell = { date: string; count: number } | null
type MonthBlock = { key: string; label: string; weeks: DayCell[][] }

const loading = ref(false)
const countByDate = ref<Record<string, number>>({})

const today = dayjs().startOf('day')
/** 含当月共 12 个自然月 */
const rangeStart = today.subtract(11, 'month').startOf('month')
const rangeEnd = today

const months = computed<MonthBlock[]>(() => {
  // 1. 逐月生成周列：列=周、行=周日~周六；非本月格置空以保持日历错位
  const blocks: MonthBlock[] = []
  for (let i = 0; i < 12; i++) {
    const monthStart = rangeStart.add(i, 'month').startOf('month')
    const monthEnd = monthStart.endOf('month')
    const weeks: DayCell[][] = []
    let cursor = monthStart.startOf('week') // 周日为一周起点
    while (!cursor.isAfter(monthEnd, 'day')) {
      const week: DayCell[] = []
      for (let d = 0; d < 7; d++) {
        if (cursor.month() !== monthStart.month()) {
          week.push(null)
        } else if (cursor.isAfter(today, 'day')) {
          week.push({ date: cursor.format('YYYY-MM-DD'), count: -1 })
        } else {
          const key = cursor.format('YYYY-MM-DD')
          week.push({ date: key, count: countByDate.value[key] || 0 })
        }
        cursor = cursor.add(1, 'day')
      }
      weeks.push(week)
    }
    blocks.push({
      key: monthStart.format('YYYY-MM'),
      label: `${monthStart.month() + 1}月`,
      weeks,
    })
  }
  return blocks
})

const totalCount = computed(() =>
  Object.values(countByDate.value).reduce((s, n) => s + (Number(n) || 0), 0),
)

function levelClass(count: number) {
  if (count < 0) return 'hm-cell hm-empty'
  if (count <= 0) return 'hm-cell hm-0'
  if (count >= 5) return 'hm-cell hm-4'
  if (count >= 3) return 'hm-cell hm-3'
  if (count >= 2) return 'hm-cell hm-2'
  return 'hm-cell hm-1'
}

function cellTitle(cell: DayCell) {
  if (!cell || cell.count < 0) return undefined
  return `${cell.date}: ${cell.count} 次`
}

async function load() {
  // 1. 无用户时清空
  if (!props.userId) {
    countByDate.value = {}
    return
  }
  // 2. 拉近 12 个月题库提交按日计数
  loading.value = true
  try {
    const resp = await getSubmissionCalendar({
      from: rangeStart.format('YYYY-MM-DD'),
      to: rangeEnd.format('YYYY-MM-DD'),
      user_id: props.userId,
    })
    const map: Record<string, number> = {}
    for (const it of resp.items || []) {
      map[String(it.date)] = Number(it.count || 0)
    }
    countByDate.value = map
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载贡献热力图失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => props.userId,
  () => {
    void load()
  },
)

onMounted(() => {
  void load()
})
</script>

<template>
  <ASpin :spinning="loading">
    <div class="hm-wrap">
      <div class="hm-meta">近一年题库提交 {{ totalCount }} 次</div>
      <div class="hm-months">
        <div v-for="m in months" :key="m.key" class="hm-month">
          <div class="hm-month-weeks">
            <div v-for="(week, wi) in m.weeks" :key="wi" class="hm-week">
              <template v-for="(cell, di) in week" :key="di">
                <div v-if="!cell" class="hm-cell hm-pad" />
                <div
                  v-else
                  :class="levelClass(cell.count)"
                  :title="cellTitle(cell)"
                />
              </template>
            </div>
          </div>
          <div class="hm-month-label">{{ m.label }}</div>
        </div>
      </div>
      <div class="hm-legend">
        <span>少</span>
        <i class="hm-cell hm-0" />
        <i class="hm-cell hm-1" />
        <i class="hm-cell hm-2" />
        <i class="hm-cell hm-3" />
        <i class="hm-cell hm-4" />
        <span>多</span>
      </div>
    </div>
  </ASpin>
</template>

<style scoped lang="less">
.hm-wrap {
  --hm-cell: 11px;
  --hm-gap: 3px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}

.hm-meta {
  font-size: 13px;
  color: rgba(0, 0, 0, 0.55);
}

/* 固定格子尺寸；月份间距均分剩余宽度，避免按月拉伸导致大小不一 */
.hm-months {
  display: flex;
  width: 100%;
  justify-content: space-between;
  align-items: flex-start;
  gap: 4px;
  overflow-x: auto;
  overflow-y: hidden;
}

.hm-month {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  flex: 0 0 auto;
}

.hm-month-weeks {
  display: flex;
  gap: var(--hm-gap);
}

.hm-week {
  display: flex;
  flex-direction: column;
  gap: var(--hm-gap);
}

.hm-cell {
  display: block;
  width: var(--hm-cell);
  height: var(--hm-cell);
  flex: none;
  border-radius: 2px;
  box-sizing: border-box;
}

.hm-pad {
  visibility: hidden;
}

.hm-empty {
  background: transparent;
}

.hm-0 {
  background: #ebedf0;
}

.hm-1 {
  background: #c6e48b;
}

.hm-2 {
  background: #7bc96f;
}

.hm-3 {
  background: #239a3b;
}

.hm-4 {
  background: #196127;
}

.hm-month-label {
  font-size: 12px;
  line-height: 1;
  text-align: center;
  color: rgba(0, 0, 0, 0.45);
  white-space: nowrap;
}

.hm-legend {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}
</style>
