<script setup lang="ts">
/**
 * 个人中心-我的竞赛：已报名竞赛，展示阶段。
 */
import { message, Modal } from 'antdv-next'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { pageMineContest, unregisterContest } from '@/api/biz/oj'

const router = useRouter()
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])
const cancelingId = ref('')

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
const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', ioi: 'IOI', homework: '作业' }

const columns = [
  { title: '标题', dataIndex: 'title' },
  { title: '模式', dataIndex: 'mode', width: 90 },
  { title: '阶段', dataIndex: 'phase', width: 100 },
  { title: '时间', dataIndex: 'time_range', width: 320 },
  { title: '题数', dataIndex: 'problem_count', width: 70 },
  { title: '操作', dataIndex: 'action', width: 100 },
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

function confirmCancel(record: any) {
  if (!record?.id || record.phase !== 'upcoming') return
  Modal.confirm({
    title: '确认取消报名',
    content:
      record.visibility === '1'
        ? '取消后你将失去该私有竞赛的访问权限，再次参赛需要管理员重新邀请。'
        : '取消后仍可在开赛前重新报名。',
    okText: '取消报名',
    okType: 'danger',
    cancelText: '保留报名',
    async onOk() {
      cancelingId.value = String(record.id)
      try {
        await unregisterContest({ contest_id: String(record.id) })
        message.success('已取消报名')
        if (items.value.length === 1 && pageNum.value > 1) pageNum.value -= 1
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '取消报名失败')
        throw e
      } finally {
        cancelingId.value = ''
      }
    },
  })
}

onMounted(loadData)
</script>

<template>
  <ACard size="small" variant="borderless" class="panel-card" title="我的竞赛">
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
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-if="record.phase === 'upcoming'"
            type="link"
            size="small"
            danger
            :loading="cancelingId === String(record.id)"
            @click.stop="confirmCancel(record)"
          >
            取消报名
          </AButton>
          <span v-else class="action-muted">-</span>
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
  </ACard>
</template>

<style scoped lang="less">
.panel-card {
  :deep(.ant-card-body) {
    padding: 12px;
  }
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
.action-muted {
  color: rgb(0 0 0 / 25%);
}
</style>
