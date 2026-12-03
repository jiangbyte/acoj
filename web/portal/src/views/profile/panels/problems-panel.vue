<script setup lang="ts">
/**
 * 个人中心-我的题目：做过的题库题，标记是否 AC。
 */
import { message } from 'antdv-next'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { pageMineProblem } from '@/api/biz/oj'

const router = useRouter()
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])

const difficultyLabel: Record<string, string> = {
  '1': '入门',
  '2': '普及',
  '3': '提高',
  '4': '省选',
  '5': 'NOI',
}

const columns = [
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'title' },
  { title: '难度', dataIndex: 'difficulty', width: 90 },
  { title: '状态', dataIndex: 'accepted', width: 100 },
]

async function loadData() {
  loading.value = true
  try {
    const resp = await pageMineProblem({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
    })
    items.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题目失败')
  } finally {
    loading.value = false
  }
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function openProblem(record: any) {
  if (!record?.problem_id) return
  router.push(`/problems/${record.problem_id}`)
}

onMounted(loadData)
</script>

<template>
  <ACard size="small" variant="borderless" class="panel-card" title="我的题目">
    <div class="panel-scroll">
      <ATable
        :columns="columns"
        :data-source="items"
        :loading="loading"
        row-key="problem_id"
        size="small"
        :pagination="false"
        :locale="{ emptyText: '暂无做过的题目' }"
        :custom-row="(record: any) => ({ onClick: () => openProblem(record) })"
        style="cursor: pointer"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'problem_key'">
            <a @click.prevent.stop="openProblem(record)">{{ record.problem_key || '-' }}</a>
          </template>
          <template v-else-if="column.dataIndex === 'difficulty'">
            {{ difficultyLabel[record.difficulty] || record.difficulty || '-' }}
          </template>
          <template v-else-if="column.dataIndex === 'accepted'">
            <ATag v-if="record.accepted === '1'" color="success">已通过</ATag>
            <ATag v-else color="default">未通过</ATag>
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
