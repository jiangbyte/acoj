<script setup lang="ts">
/**
 * 评测状态列表：筛选 + 表格（仅正式提交，无统计卡片）。
 */
import { LANGUAGE_OPTIONS } from '@light/shared/oj/languages'
import { normalizeVerdict, verdictColor, verdictLabel } from '@light/shared/oj/verdict'
import { message } from 'antdv-next'
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { pageSubmission } from '@/api/oj'
import { useUserStore } from '@/stores/user'

defineOptions({ name: 'PortalStatusList' })

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const languageOptions = LANGUAGE_OPTIONS
const verdictOptions = [
  { label: 'AC', value: 'AC' },
  { label: 'WA', value: 'WA' },
  { label: 'TLE', value: 'TLE' },
  { label: 'MLE', value: 'MLE' },
  { label: 'RE', value: 'RE' },
  { label: 'CE', value: 'CE' },
  { label: 'SE', value: 'SE' },
  { label: 'Pending', value: 'Pending' },
]

const query = reactive({
  problem_id: '',
  language: undefined as string | undefined,
  verdict: undefined as string | undefined,
  mine: false,
})
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])

const columns = [
  { title: 'ID', dataIndex: 'id', width: 90 },
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'problem_title' },
  { title: '结果', dataIndex: 'verdict', width: 140 },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '时间', dataIndex: 'time_ms', width: 90 },
  { title: '内存', dataIndex: 'memory_kb', width: 100 },
  { title: '提交时间', dataIndex: 'created_at', width: 180 },
]

async function loadData() {
  if (!userStore.isLogin) {
    items.value = []
    total.value = 0
    return
  }
  loading.value = true
  try {
    const resp = await pageSubmission({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      problem_id: query.problem_id || undefined,
      language: query.language,
      verdict: query.verdict,
      mine: query.mine ? '1' : undefined,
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

function syncFromRoute() {
  query.problem_id = String(route.query.problem_id || '')
  query.mine = route.query.mine === '1'
  query.verdict = route.query.verdict ? String(route.query.verdict) : undefined
  query.language = route.query.language ? String(route.query.language) : undefined
}

function onSearch() {
  pageNum.value = 1
  router.replace({
    path: '/status',
    query: {
      problem_id: query.problem_id || undefined,
      verdict: query.verdict || undefined,
      language: query.language || undefined,
      mine: query.mine ? '1' : undefined,
    },
  })
  loadData()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function openDetail(record: any) {
  router.push(`/status/${record.id}`)
}

watch(
  () => route.fullPath,
  () => {
    syncFromRoute()
    loadData()
  },
)

onMounted(() => {
  syncFromRoute()
  if (!userStore.isLogin) {
    message.info('登录后可查看提交记录')
  }
  loadData()
})
</script>

<template>
  <div class="oj-page">
    <h1 class="title">评测状态</h1>

    <div class="toolbar">
      <AInput
        v-model:value="query.problem_id"
        placeholder="题目 ID"
        allow-clear
        style="width: 160px"
      />
      <ASelect
        v-model:value="query.language"
        allow-clear
        placeholder="语言"
        style="width: 120px"
        :options="languageOptions"
      />
      <ASelect
        v-model:value="query.verdict"
        allow-clear
        placeholder="结果"
        style="width: 140px"
        :options="verdictOptions"
      />
      <ACheckbox v-model:checked="query.mine">只看我的</ACheckbox>
      <AButton type="primary" @click="onSearch">筛选</AButton>
      <AButton v-if="!userStore.isLogin" @click="router.push('/login')">去登录</AButton>
    </div>

    <ATable
      :columns="columns"
      :data-source="items"
      :loading="loading"
      row-key="id"
      size="middle"
      :pagination="false"
      :scroll="{ x: 900 }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'id'">
          <a @click.prevent="openDetail(record)">{{ record.id }}</a>
        </template>
        <template v-else-if="column.dataIndex === 'problem_key'">
          <a @click.prevent="router.push(`/problems/${record.problem_id}`)">
            {{ record.problem_key }}
          </a>
        </template>
        <template v-else-if="column.dataIndex === 'verdict'">
          <ATag :color="verdictColor(normalizeVerdict(record.status, record.verdict))">
            {{ verdictLabel(normalizeVerdict(record.status, record.verdict)) }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'time_ms'">{{ record.time_ms }} ms</template>
        <template v-else-if="column.dataIndex === 'memory_kb'">{{ record.memory_kb }} KB</template>
      </template>
    </ATable>

    <div class="pager">
      <APagination
        v-model:current="pageNum"
        v-model:page-size="pageSize"
        :total="total"
        show-size-changer
        @change="onPageChange"
      />
    </div>
  </div>
</template>

<style scoped>
.oj-page {
  max-width: 1100px;
  margin: 0 auto;
  padding: 24px 16px 48px;
}
.title {
  margin: 0 0 16px;
  font-size: 24px;
}
.toolbar {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 16px;
  align-items: center;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
