<script setup lang="ts">
/**
 * 用户主页全年贡献热力图：近 53 周题库正式提交按日着色。
 */
import { message } from 'antdv-next'
import dayjs from 'dayjs'
import { computed, onMounted, ref, watch } from 'vue'

import { getSubmissionCalendar } from '@/api/biz/oj'

const props = defineProps<{ userId: string }>()

const loading = ref(false)
const countByDate = ref<Record<string, number>>({})

const end = dayjs().startOf('day')
const start = end.subtract(52, 'week').startOf('week') // 周日起
const gridEnd = end.endOf('week')

const weeks = computed(() => {
  const cols: { date: string; count: number }[][] = []
  let cursor = start
  while (!cursor.isAfter(gridEnd, 'day')) {
    const week: { date: string; count: number }[] = []
    for (let i = 0; i < 7; i++) {
      const key = cursor.format('YYYY-MM-DD')
      week.push({
        date: key,
        count: cursor.isAfter(end, 'day') ? -1 : countByDate.value[key] || 0,
      })
      cursor = cursor.add(1, 'day')
    }
    cols.push(week)
  }
  return cols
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

async function load() {
  if (!props.userId) {
    countByDate.value = {}
    return
  }
  loading.value = true
  try {
    const resp = await getSubmissionCalendar({
      from: start.format('YYYY-MM-DD'),
      to: end.format('YYYY-MM-DD'),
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
      <div class="hm-scroll">
        <div class="hm-grid">
          <div v-for="(week, wi) in weeks" :key="wi" class="hm-week">
            <div
              v-for="(d, di) in week"
              :key="di"
              class="hm-cell-wrap"
              :title="d.count < 0 ? '' : `${d.date}: ${d.count} 次`"
            >
              <div :class="levelClass(d.count)" />
            </div>
          </div>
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
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hm-meta {
  font-size: 13px;
  color: rgba(0, 0, 0, 0.55);
}

.hm-scroll {
  overflow-x: auto;
  padding-bottom: 4px;
}

.hm-grid {
  display: flex;
  gap: 3px;
  width: max-content;
}

.hm-week {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.hm-cell-wrap {
  width: 11px;
  height: 11px;
}

.hm-cell {
  display: block;
  width: 11px;
  height: 11px;
  border-radius: 2px;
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

.hm-legend {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}
</style>
