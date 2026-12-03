<script setup lang="ts">
/**
 * 个人中心-我的竞赛：已报名竞赛，展示阶段。
 */
import { message } from 'antdv-next'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { pageMineContest } from '@/api/biz/oj'

const router = useRouter()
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

const columns = [
  { title: '标题', dataIndex: 'title' },
  { title: '模式', dataIndex: 'mode', width: 90 },
  { title: '阶段', dataIndex: 'phase', width: 100 },
  { title: '时间', dataIndex: 'time_range', width: 320 },
  { title: '题数', dataIndex: 'problem_count', width: 70 },
]

async function loadData() {
  loading.value = true
  try {
    const resp = await pageMineContest({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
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

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function openDetail(record: any) {
  if (!record?.id) return
  router.push(`/contests/${record.id}`)
}

onMounted(loadData)
</script>

<template>
  <ACard size="small" variant="borderless" class="panel-card" title="我的竞赛">
    <div class="panel-scroll">
      <ATable
        :columns="columns"
        :data-source="items"
        :loading="loading"
        row-key="id"
        size="small"
        :pagination="false"
        :locale="{ emptyText: '暂无报名的竞赛' }"
        :custom-row="(record: any) => ({ onClick: () => openDetail(record) })"
        style="cursor: pointer"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'title'">
            <a @click.prevent.stop="openDetail(record)">{{ record.title }}</a>
          </template>
          <template v-else-if="column.dataIndex === 'mode'">
            {{ modeText[record.mode] || record.mode }}
          </template>
          <template v-else-if="column.dataIndex === 'phase'">
            <ATag :color="phaseColor[record.phase] || 'default'">
              {{ phaseText[record.phase] || record.phase }}
            </ATag>
          </template>
        </template>
      </ATable>
      <div class="pager">
        <APagination
          v-model:current="pageNum"
          v-model:page-size="pageSize"
          :total="total"
          size="small"
          show-size-changer
          :show-total="(t: number) => `共 ${t} 条`"
          @change="onPageChange"
        />
      </div>
    </div>
  </ACard>
</template>

<style scoped lang="less">
.panel-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;

  :deep(.ant-card-body) {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    padding: 12px;
  }
}

.panel-scroll {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  overflow: auto;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
