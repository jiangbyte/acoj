<script setup lang="ts">
/**
 * 门户竞赛列表：阶段筛选 + 独立分页脚，对齐题库列表交互。
 */
import { message } from 'antdv-next'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { pageContest } from '@/api/biz/oj'

defineOptions({ name: 'PortalContestList' })

const router = useRouter()
/** 空串表示全部，避免 Radio 的 undefined 值不稳定 */
const phase = ref('')
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])

const phaseText: Record<string, string> = {
  upcoming: '未开始',
  running: '进行中',
  ended: '已结束',
}
const phaseColor: Record<string, string> = {
  upcoming: 'blue',
  running: 'green',
  ended: 'default',
}
const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', homework: '作业' }

const phaseOptions = [
  { label: '全部', value: '' },
  { label: '未开始', value: 'upcoming' },
  { label: '进行中', value: 'running' },
  { label: '已结束', value: 'ended' },
]

const columns = [
  { title: '标题', dataIndex: 'title' },
  { title: '模式', dataIndex: 'mode', width: 90 },
  { title: '阶段', dataIndex: 'phase', width: 100 },
  { title: '时间', dataIndex: 'time_range', width: 320 },
  { title: '题数', dataIndex: 'problem_count', width: 70 },
  { title: '报名', dataIndex: 'register_count', width: 70 },
  { title: '', dataIndex: 'registered', width: 90 },
]

async function loadData() {
  loading.value = true
  try {
    const resp = await pageContest({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      phase: phase.value || undefined,
    })
    items.value = (resp.items || []).map((it: any) => ({
      ...it,
      time_range: `${it.start_at || ''} ~ ${it.end_at || ''}`,
    }))
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载竞赛失败')
  } finally {
    loading.value = false
  }
}

function onPhaseChange() {
  pageNum.value = 1
  loadData()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function openDetail(record: any) {
  router.push(`/contests/${record.id}`)
}

onMounted(loadData)
</script>

<template>
  <div class="oj-page">
    <ACard title="竞赛" variant="outlined">
      <template #extra>
        <ARadioGroup
          v-model:value="phase"
          option-type="button"
          :options="phaseOptions"
          @change="onPhaseChange"
        />
      </template>

      <ATable
        :columns="columns"
        :data-source="items"
        :loading="loading"
        row-key="id"
        size="middle"
        :pagination="false"
        :scroll="{ x: 720 }"
        class="contest-table"
        :custom-row="(record: any) => ({ onClick: () => openDetail(record) })"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'title'">
            <a class="title-link" @click.prevent="openDetail(record)">{{ record.title }}</a>
          </template>
          <template v-else-if="column.dataIndex === 'mode'">
            {{ modeText[record.mode] || record.mode }}
          </template>
          <template v-else-if="column.dataIndex === 'phase'">
            <ATag :color="phaseColor[record.phase] || 'default'">
              {{ phaseText[record.phase] || record.phase }}
            </ATag>
          </template>
          <template v-else-if="column.dataIndex === 'registered'">
            <ATag v-if="record.registered === '1'" color="green">已报名</ATag>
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
    </ACard>
  </div>
</template>

<style scoped>
.oj-page {
  max-width: 1100px;
  margin: 0 auto;
  padding: 24px 16px 48px;
}
.title-link {
  color: inherit;
  font-weight: 500;
}
.title-link:hover {
  color: #1677ff;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
.contest-table :deep(.ant-table-row) {
  cursor: pointer;
}
</style>
