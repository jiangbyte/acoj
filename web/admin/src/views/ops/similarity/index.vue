<script setup lang="ts">
/**
 * 相似节点维护面板：节点状态、查重队列、失败率。
 */
import { message } from 'antdv-next'
import dayjs from 'dayjs'
import { computed, onBeforeUnmount, ref } from 'vue'

import {
  fetchSimilarityMetric,
  fetchSimilarityNodes,
  fetchSimilarityQueue,
} from '@/api/ops/similarity'
import OpsChart from '@/components/biz/ops/ops-chart/index.vue'

defineOptions({ name: 'OpsSimilarity' })

const loading = ref(false)
const nodes = ref<any[]>([])
const queuePending = ref('0')
const metric = ref<any>({})

const onlineNodes = computed(() => nodes.value.filter((x) => x.healthy === '1').length)
const nodeStatusOption = computed(() => ({
  tooltip: { trigger: 'item' },
  legend: { bottom: 0, icon: 'circle' },
  series: [
    {
      type: 'pie',
      radius: ['56%', '76%'],
      center: ['50%', '44%'],
      label: { show: false },
      data: [
        { name: '在线', value: onlineNodes.value, itemStyle: { color: '#52c41a' } },
        {
          name: '离线',
          value: Math.max(nodes.value.length - onlineNodes.value, 0),
          itemStyle: { color: '#ff4d4f' },
        },
      ],
    },
  ],
}))

const metricDone = computed(() => Number(metric.value.done || 0))
const metricFailed = computed(() => Number(metric.value.failed || 0))
const taskResultOption = computed(() => ({
  tooltip: { trigger: 'item' },
  legend: { bottom: 0, icon: 'circle' },
  series: [
    {
      type: 'pie',
      radius: ['56%', '76%'],
      center: ['50%', '44%'],
      label: { show: false },
      data: [
        { name: '完成', value: metricDone.value, itemStyle: { color: '#52c41a' } },
        { name: '失败', value: metricFailed.value, itemStyle: { color: '#ff4d4f' } },
      ],
    },
  ],
}))

const columns = [
  { title: '节点 ID', dataIndex: 'node_id' },
  { title: '地址', dataIndex: 'http_addr' },
  { title: '健康', dataIndex: 'healthy', width: 90 },
  { title: '在途', dataIndex: 'in_flight', width: 90 },
  { title: '容量', dataIndex: 'max_concurrent', width: 90 },
  { title: '能力 / 路由', dataIndex: 'capabilities' },
  { title: '心跳', dataIndex: 'last_seen_at', width: 150 },
]

function heartbeatAge(v: string) {
  if (!v) return '-'
  const t = dayjs(v)
  if (!t.isValid()) return '-'
  const s = dayjs().diff(t, 'second')
  if (s < 60) return `${s} 秒前`
  if (s < 3600) return `${Math.floor(s / 60)} 分钟前`
  return `${Math.floor(s / 3600)} 小时前`
}

/** 把 0~1 的失败率转成百分比文案。 */
function ratePercent(v?: string) {
  const n = Number(v ?? 0)
  if (!Number.isFinite(n)) return '-'
  return `${(n * 100).toFixed(1)}%`
}

async function loadData() {
  loading.value = true
  try {
    // 1. 并发拉取节点列表、队列、失败率
    const [n, q, m] = await Promise.all([
      fetchSimilarityNodes(),
      fetchSimilarityQueue(),
      fetchSimilarityMetric(),
    ])
    nodes.value = n.items ?? []
    queuePending.value = q.items?.[0]?.pending ?? '0'
    metric.value = m ?? {}
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载相似节点失败')
  } finally {
    loading.value = false
  }
}

let timer: ReturnType<typeof setInterval> | undefined
loadData()
timer = setInterval(loadData, 10000)
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="page ops-page">
    <section class="kpi-row">
      <div class="kpi-card">
        <div class="kpi-label">在线节点 / 总数</div>
        <div class="kpi-value">{{ onlineNodes }} / {{ nodes.length }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">查重队列积压</div>
        <div class="kpi-value">{{ queuePending }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">失败率（滚动窗口）</div>
        <div class="kpi-value">{{ ratePercent(metric.failure_rate) }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">完成 / 失败</div>
        <div class="kpi-value">{{ metric.done ?? 0 }} / {{ metric.failed ?? 0 }}</div>
      </div>
    </section>

    <section class="chart-grid">
      <ACard title="节点健康" variant="borderless" :bordered="false">
        <OpsChart v-if="nodes.length" :option="nodeStatusOption" />
        <AEmpty v-else description="暂无节点数据" />
      </ACard>
      <ACard title="任务结果" variant="borderless" :bordered="false">
        <OpsChart v-if="metricDone + metricFailed > 0" :option="taskResultOption" />
        <AEmpty v-else description="当前滚动窗口暂无结果" />
      </ACard>
    </section>

    <ACard title="相似节点" variant="borderless" :bordered="false">
      <template #extra>
        <AButton type="text" size="small" :loading="loading" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <ATable
        :columns="columns"
        :data-source="nodes"
        :loading="loading"
        row-key="node_id"
        size="small"
        :pagination="false"
        :scroll="{ x: 'max-content' }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'healthy'">
            <ATag :color="record.healthy === '1' ? 'green' : 'red'">
              {{ record.healthy === '1' ? '在线' : '离线' }}
            </ATag>
          </template>
          <template v-else-if="column.dataIndex === 'capabilities'">
            <ASpace v-if="record.capabilities?.length">
              <ATag v-for="c in record.capabilities" :key="c">{{ c }}</ATag>
            </ASpace>
            <span v-else>-</span>
          </template>
          <template v-else-if="column.dataIndex === 'last_seen_at'">
            {{ heartbeatAge(record.last_seen_at) }}
          </template>
        </template>
        <template #emptyText>
          <AEmpty description="暂无节点数据，等待采集初始化" />
        </template>
      </ATable>
    </ACard>
  </div>
</template>

<style scoped>
.ops-page {
  display: flex;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  gap: 12px;
  overflow-x: hidden;
  overflow-y: auto;
}

.ops-page > * {
  flex-shrink: 0;
}

.kpi-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.chart-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

@media (max-width: 900px) {
  .kpi-row,
  .chart-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .kpi-row,
  .chart-grid {
    grid-template-columns: 1fr;
  }
}

.kpi-card {
  padding: 14px 16px;
  border-radius: var(--app-border-radius, 6px);
  background: var(--ant-color-bg-container, #fff);
  box-shadow: var(--app-card-shadow);
}

.kpi-label {
  color: var(--ant-color-text-secondary, rgba(0, 0, 0, 0.45));
  font-size: 13px;
}

.kpi-value {
  margin-top: 4px;
  color: var(--ant-color-text, rgba(0, 0, 0, 0.88));
  font-size: 24px;
  font-weight: 650;
  line-height: 1.15;
  font-variant-numeric: tabular-nums;
}
</style>
