<script setup lang="ts">
/**
 * 评测状态列表：仅题库正式提交；竞赛提交只在管理端可见。
 */
import { LANGUAGE_OPTIONS } from '@/lib/oj/languages'
import { normalizeVerdict, verdictColor, verdictLabel } from '@/lib/oj/verdict'
import { message } from 'antdv-next'
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { pageSubmission } from '@/api/biz/oj'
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
  { title: '用户', dataIndex: 'nickname', width: 120 },
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'problem_title' },
  { title: '结果', dataIndex: 'verdict', width: 140 },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '源码', dataIndex: 'source_public', width: 72 },
  { title: '时间', dataIndex: 'time_ms', width: 90 },
  { title: '内存', dataIndex: 'memory_kb', width: 100 },
  { title: '提交时间', dataIndex: 'created_at', width: 180 },
]

async function loadData() {
  if (query.mine && !userStore.isLogin) {
    items.value = []
    total.value = 0
    message.info('登录后可查看自己的提交')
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

/** 写回 URL 并重新拉取，保证刷新/分享筛选条件可还原。 */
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

function openUser(record: any) {
  if (!record?.user_id) return
  router.push(`/user/${record.user_id}`)
}

function userLabel(record: any) {
  return record.nickname || '用户'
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
  loadData()
})
</script>

<template>
  <div class="oj-page">
    <div class="layout">
      <div class="main">
        <ACard title="评测" variant="outlined">
          <template #extra>
            <div class="toolbar-filters">
              <AInput
                v-model:value="query.problem_id"
                placeholder="题目 ID"
                allow-clear
                style="width: 160px"
                @press-enter="onSearch"
              />
              <ASelect
                v-model:value="query.language"
                allow-clear
                placeholder="语言"
                style="width: 140px"
                :options="languageOptions"
                @change="onSearch"
              />
              <ASelect
                v-model:value="query.verdict"
                allow-clear
                placeholder="结果"
                style="width: 140px"
                :options="verdictOptions"
                @change="onSearch"
              />
              <ACheckbox v-model:checked="query.mine" @change="onSearch">只看我的</ACheckbox>
              <AButton type="primary" @click="onSearch">筛选</AButton>
              <AButton v-if="!userStore.isLogin" @click="router.push('/login')">去登录</AButton>
            </div>
          </template>

          <ATable
            :columns="columns"
            :data-source="items"
            :loading="loading"
            row-key="id"
            size="middle"
            :pagination="false"
            :scroll="{ x: 1000 }"
            class="status-table"
            :custom-row="(record: any) => ({ onClick: () => openDetail(record) })"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.dataIndex === 'id'">
                <a class="title-link" @click.prevent="openDetail(record)">{{ record.id }}</a>
              </template>
              <template v-else-if="column.dataIndex === 'nickname'">
                <a v-if="record.user_id" class="title-link" @click.prevent.stop="openUser(record)">
                  {{ userLabel(record) }}
                </a>
                <span v-else>{{ userLabel(record) }}</span>
              </template>
              <template v-else-if="column.dataIndex === 'problem_key'">
                <a
                  class="title-link"
                  @click.prevent.stop="router.push(`/problems/${record.problem_id}`)"
                >
                  {{ record.problem_key }}
                </a>
              </template>
              <template v-else-if="column.dataIndex === 'problem_title'">
                <a
                  class="title-link"
                  @click.prevent.stop="router.push(`/problems/${record.problem_id}`)"
                >
                  {{ record.problem_title || '-' }}
                </a>
              </template>
              <template v-else-if="column.dataIndex === 'verdict'">
                <ATag :color="verdictColor(normalizeVerdict(record.status, record.verdict))">
                  {{ verdictLabel(normalizeVerdict(record.status, record.verdict)) }}
                </ATag>
              </template>
              <template v-else-if="column.dataIndex === 'source_public'">
                <ATag :color="record.source_public === '1' ? 'green' : 'default'">
                  {{ record.source_public === '1' ? '公开' : '私密' }}
                </ATag>
              </template>
              <template v-else-if="column.dataIndex === 'time_ms'"
                >{{ record.time_ms }} ms</template
              >
              <template v-else-if="column.dataIndex === 'memory_kb'">
                {{ record.memory_kb }} KB
              </template>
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
        </ACard>
      </div>
    </div>
  </div>
</template>

<style scoped>
.oj-page {
  width: 100%;
  box-sizing: border-box;
  padding: 24px 20px 48px;
}
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}
.main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.toolbar-filters {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  align-items: center;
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
.status-table :deep(.ant-table-row) {
  cursor: pointer;
}
</style>
