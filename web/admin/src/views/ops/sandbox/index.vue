<script setup lang="ts">
/**
 * 沙箱节点维护面板：节点心跳、容量、队列、健康状态与任务路由。
 */
import { message } from 'antdv-next'
import dayjs from 'dayjs'
import { computed, onBeforeUnmount, ref } from 'vue'

import { fetchSandboxNodes, fetchSandboxOverview, fetchSandboxQueue } from '@/api/ops/sandbox'
import OpsChart from '@/components/biz/ops/ops-chart/index.vue'

defineOptions({ name: 'OpsSandbox' })

const loading = ref(false)
const nodes = ref<any[]>([])
const overview = ref<any>({})
const queuePending = ref('0')

const nodeStatusOption = computed(() => {
  const online = Number(overview.value.online || 0)
  const total = Number(overview.value.total || 0)
  return {
    tooltip: { trigger: 'item' },
    legend: { bottom: 0, icon: 'circle' },
    series: [
      {
        type: 'pie',
        radius: ['56%', '76%'],
        center: ['50%', '44%'],
        label: { show: false },
        data: [
          { name: '在线', value: online, itemStyle: { color: '#52c41a' } },
          { name: '离线', value: Math.max(total - online, 0), itemStyle: { color: '#ff4d4f' } },
        ],
      },
    ],
  }
})

const capacityUsed = computed(() => Number(overview.value.in_flight || 0))
const capacityTotal = computed(() => Number(overview.value.max_concurrent || 0))
const capacityOption = computed(() => {
  const ratio = capacityTotal.value > 0 ? capacityUsed.value / capacityTotal.value : 0
  const color = ratio >= 0.85 ? '#ff4d4f' : ratio >= 0.65 ? '#faad14' : '#1677ff'
  return {
    tooltip: { formatter: () => `在途 ${capacityUsed.value} / 容量 ${capacityTotal.value}` },
    series: [
      {
        type: 'gauge',
        min: 0,
        max: Math.max(capacityTotal.value, 1),
        startAngle: 210,
        endAngle: -30,
        axisLine: { lineStyle: { width: 14, color: [[1, '#f0f0f0']] } },
        progress: { show: true, width: 14, roundCap: true, itemStyle: { color } },
        pointer: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        detail: {
          offsetCenter: [0, '8%'],
          fontSize: 22,
          fontWeight: 650,
          color: '#262626',
          formatter: `${capacityUsed.value} / ${capacityTotal.value}`,
        },
        data: [{ value: capacityUsed.value }],
      },
    ],
  }
})

const columns = [
  { title: '节点 ID', dataIndex: 'node_id' },
  { title: '地址', dataIndex: 'http_addr' },
  { title: '健康', dataIndex: 'healthy', width: 90 },
  { title: '在途', dataIndex: 'in_flight', width: 90 },
  { title: '容量', dataIndex: 'max_concurrent', width: 90 },
  { title: '能力 / 路由', dataIndex: 'capabilities' },
  { title: '心跳', dataIndex: 'last_seen_at', width: 150 },
]

/** 把采集时间戳换算成「多久之前」的心跳年龄。 */
function heartbeatAge(v: string) {
  if (!v) return '-'
  const t = dayjs(v)
  if (!t.isValid()) return '-'
  const s = dayjs().diff(t, 'second')
  if (s < 60) return `${s} 秒前`
  if (s < 3600) return `${Math.floor(s / 60)} 分钟前`
  return `${Math.floor(s / 3600)} 小时前`
}

async function loadData() {
  loading.value = true
  try {
    // 1. 并发拉取节点列表、概览、队列快照
    const [n, o, q] = await Promise.all([
      fetchSandboxNodes(),
      fetchSandboxOverview(),
      fetchSandboxQueue(),
    ])
    nodes.value = n.items ?? []
    overview.value = o ?? {}
    queuePending.value = q.items?.[0]?.pending ?? '0'
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载沙箱节点失败')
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
        <div class="kpi-value">{{ overview.online ?? '-' }} / {{ overview.total ?? '-' }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">总并发容量</div>
        <div class="kpi-value">{{ overview.max_concurrent ?? '-' }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">总在途任务</div>
        <div class="kpi-value">{{ overview.in_flight ?? '-' }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">提交队列积压</div>
        <div class="kpi-value">{{ queuePending }}</div>
      </div>
    </section>

    <section class="chart-grid">
      <ACard title="节点健康" variant="borderless" :bordered="false">
        <OpsChart v-if="Number(overview.total || 0) > 0" :option="nodeStatusOption" />
        <AEmpty v-else description="暂无节点数据" />
      </ACard>
      <ACard title="并发容量" variant="borderless" :bordered="false">
        <OpsChart v-if="Number(overview.max_concurrent || 0) > 0" :option="capacityOption" />
        <AEmpty v-else description="暂无容量数据" />
      </ACard>
    </section>

    <ACard title="沙箱节点" variant="borderless" :bordered="false">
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
