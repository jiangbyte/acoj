<script setup lang="ts">
/**
 * 系统运营管理面板：跨服务健康、容量、延迟、错误率与告警。
 */
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, ref } from 'vue'

import { ackSystemAlert, fetchSystemOverview, pageSystemAlert } from '@/api/ops/system'
import OpsChart from '@/components/biz/ops/ops-chart/index.vue'

defineOptions({ name: 'OpsSystem' })

const overviewLoading = ref(false)
const healthItems = ref<any[]>([])

const alertLoading = ref(false)
const alertItems = ref<any[]>([])
const alertPage = ref(1)
const alertPageSize = ref(10)
const alertTotal = ref(0)

const healthyCount = computed(() => healthItems.value.filter((x) => x.status === 'ok').length)
const unhealthyCount = computed(() => healthItems.value.length - healthyCount.value)
const healthStatusOption = computed(() => ({
  tooltip: { trigger: 'item' },
  legend: { bottom: 0, icon: 'circle' },
  series: [
    {
      type: 'pie',
      radius: ['56%', '76%'],
      center: ['50%', '44%'],
      label: { show: false },
      data: [
        { name: '正常', value: healthyCount.value, itemStyle: { color: '#52c41a' } },
        { name: '不可用', value: unhealthyCount.value, itemStyle: { color: '#ff4d4f' } },
      ],
    },
  ],
}))

const latencyOption = computed(() => {
  const items = [...healthItems.value]
    .sort((a, b) => Number(b.latency_ms || 0) - Number(a.latency_ms || 0))
    .slice(0, 8)
  return {
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    grid: { left: 72, right: 24, top: 16, bottom: 24 },
    xAxis: {
      type: 'value',
      name: 'ms',
      minInterval: 1,
      axisLine: { show: false },
      axisTick: { show: false },
      splitLine: { lineStyle: { color: '#f0f0f0' } },
    },
    yAxis: {
      type: 'category',
      inverse: true,
      data: items.map((x) => x.name),
      axisLine: { show: false },
      axisTick: { show: false },
    },
    series: [
      {
        type: 'bar',
        barMaxWidth: 18,
        data: items.map((x) => ({
          value: Number(x.latency_ms || 0),
          itemStyle: { color: x.status === 'ok' ? '#1677ff' : '#ff4d4f' },
        })),
      },
    ],
  }
})

const healthColumns = [
  { title: '服务', dataIndex: 'name' },
  { title: '类型', dataIndex: 'kind', width: 100 },
  { title: '状态', dataIndex: 'status', width: 110 },
  { title: '延迟', dataIndex: 'latency_ms', width: 100 },
  { title: '错误率', dataIndex: 'error_rate', width: 110 },
  { title: '容量', dataIndex: 'capacity', width: 120 },
]

const alertColumns = [
  { title: '时间', dataIndex: 'time', width: 180 },
  { title: '级别', dataIndex: 'level', width: 90 },
  { title: '服务', dataIndex: 'service', width: 120 },
  { title: '规则', dataIndex: 'rule', width: 200 },
  { title: '消息', dataIndex: 'message' },
  { title: '状态', dataIndex: 'acked', width: 90 },
  { title: '操作', dataIndex: 'action', width: 90 },
]

const kindLabel: Record<string, string> = { app: '应用', infra: '依赖' }
const levelColor: Record<string, string> = { info: 'blue', warn: 'orange', critical: 'red' }

function ratePercent(v?: string) {
  const n = Number(v ?? 0)
  if (!Number.isFinite(n)) return '-'
  return `${(n * 100).toFixed(1)}%`
}

async function loadOverview() {
  overviewLoading.value = true
  try {
    // 1. 拉取跨服务健康矩阵
    const resp = await fetchSystemOverview()
    healthItems.value = resp.items ?? []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载系统健康失败')
  } finally {
    overviewLoading.value = false
  }
}

async function loadAlerts() {
  alertLoading.value = true
  try {
    // 2. 拉取告警分页
    const resp = await pageSystemAlert({
      page: String(alertPage.value),
      page_size: String(alertPageSize.value),
    })
    alertItems.value = resp.items ?? []
    alertTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载告警失败')
  } finally {
    alertLoading.value = false
  }
}

function onAlertPageChange(pagination: any) {
  alertPage.value = pagination.current
  alertPageSize.value = pagination.pageSize
  loadAlerts()
}

async function confirmAck(row: any) {
  if (row.acked === '1') return
  try {
    // 3. 标记告警已确认并刷新
    await ackSystemAlert({ id: row.id })
    message.success('已确认')
    await loadAlerts()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '确认失败')
  }
}

let timer: ReturnType<typeof setInterval> | undefined
loadOverview()
loadAlerts()
timer = setInterval(() => {
  loadOverview()
  loadAlerts()
}, 10000)
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="page ops-page">
    <section class="chart-grid">
      <ACard title="健康状态分布" variant="borderless" :bordered="false">
        <OpsChart v-if="healthItems.length" :option="healthStatusOption" />
        <AEmpty v-else description="暂无健康数据" />
      </ACard>
      <ACard title="服务延迟" variant="borderless" :bordered="false">
        <OpsChart v-if="healthItems.length" :option="latencyOption" height="260px" />
        <AEmpty v-else description="暂无延迟数据" />
      </ACard>
    </section>

    <ACard title="跨服务健康" variant="borderless" :bordered="false">
      <template #extra>
        <AButton type="text" size="small" :loading="overviewLoading" @click="loadOverview">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <ATable
        :columns="healthColumns"
        :data-source="healthItems"
        :loading="overviewLoading"
        row-key="name"
        size="small"
        :pagination="false"
        :scroll="{ x: 'max-content' }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'kind'">
            {{ kindLabel[record.kind] || record.kind }}
          </template>
          <template v-else-if="column.dataIndex === 'status'">
            <ATag :color="record.status === 'ok' ? 'green' : 'red'">
              {{ record.status === 'ok' ? '正常' : '不可用' }}
            </ATag>
          </template>
          <template v-else-if="column.dataIndex === 'latency_ms'">
            {{ record.latency_ms ? `${record.latency_ms} ms` : '-' }}
          </template>
          <template v-else-if="column.dataIndex === 'error_rate'">
            {{ ratePercent(record.error_rate) }}
          </template>
          <template v-else-if="column.dataIndex === 'capacity'">
            {{ record.capacity || '-' }}
          </template>
        </template>
        <template #emptyText>
          <AEmpty description="暂无健康数据，等待采集初始化" />
        </template>
      </ATable>
    </ACard>

    <ACard title="告警" variant="borderless" :bordered="false">
      <ATable
        :columns="alertColumns"
        :data-source="alertItems"
        :loading="alertLoading"
        row-key="id"
        size="small"
        :scroll="{ x: 'max-content' }"
        :pagination="{
          current: alertPage,
          pageSize: alertPageSize,
          total: alertTotal,
          showSizeChanger: true,
        }"
        @change="onAlertPageChange"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'level'">
            <ATag :color="levelColor[record.level] || 'default'">{{ record.level }}</ATag>
          </template>
          <template v-else-if="column.dataIndex === 'acked'">
            <ATag :color="record.acked === '1' ? 'default' : 'orange'">
              {{ record.acked === '1' ? '已确认' : '未确认' }}
            </ATag>
          </template>
          <template v-else-if="column.dataIndex === 'action'">
            <AButton
              type="link"
              size="small"
              :disabled="record.acked === '1'"
              @click="confirmAck(record)"
            >
              确认
            </AButton>
          </template>
        </template>
        <template #emptyText>
          <AEmpty description="暂无告警" />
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

.chart-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.75fr) minmax(0, 1.25fr);
  gap: 12px;
}

@media (max-width: 720px) {
  .chart-grid {
    grid-template-columns: 1fr;
  }
}
</style>
