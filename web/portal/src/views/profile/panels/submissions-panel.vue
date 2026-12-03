<script setup lang="ts">
/**
 * 个人中心-我的提交：题库正式提交，固定 mine=1，不跳转评测页。
 */
import { normalizeVerdict, verdictColor, verdictLabel } from '@light/shared/oj/verdict'
import { message } from 'antdv-next'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { pageSubmission } from '@/api/biz/oj'

const router = useRouter()
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])

const columns = [
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'problem_title' },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '结果', dataIndex: 'verdict', width: 120 },
  { title: '提交时间', dataIndex: 'created_at', width: 180 },
]

async function loadData() {
  loading.value = true
  try {
    const resp = await pageSubmission({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      mine: '1',
    })
    items.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载提交失败')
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
  router.push(`/status/${record.id}`)
}

onMounted(loadData)
</script>

<template>
  <ACard size="small" variant="borderless" class="panel-card" title="我的提交">
    <div class="panel-scroll">
      <ATable
        :columns="columns"
        :data-source="items"
        :loading="loading"
        row-key="id"
        size="small"
        :pagination="false"
        :locale="{ emptyText: '暂无提交记录' }"
        :custom-row="(record: any) => ({ onClick: () => openDetail(record) })"
        style="cursor: pointer"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'verdict'">
            <ATag :color="verdictColor(normalizeVerdict(record.status, record.verdict))">
              {{ verdictLabel(normalizeVerdict(record.status, record.verdict)) }}
            </ATag>
          </template>
          <template v-else-if="column.dataIndex === 'problem_key'">
            <a @click.prevent.stop="openDetail(record)">{{ record.problem_key || '-' }}</a>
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
