<script setup lang="ts">
/**
 * 门户题库：顶部分类 + 右侧标签，筛选均走后端 page 接口。
 */
import { message } from 'antdv-next'
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { listCategories, listTags, pageProblem } from '@/api/biz/oj'
import PracticeCalendar from '@/components/biz/oj/practice-calendar/index.vue'

defineOptions({ name: 'PortalProblemList' })

const router = useRouter()

const difficultyOptions = [
  { label: '入门', value: '1' },
  { label: '普及', value: '2' },
  { label: '提高', value: '3' },
  { label: '省选', value: '4' },
  { label: 'NOI', value: '5' },
]
const difficultyLabel: Record<string, string> = {
  '1': '入门',
  '2': '普及',
  '3': '提高',
  '4': '省选',
  '5': 'NOI',
}
const difficultyColor: Record<string, string> = {
  '1': 'green',
  '2': 'blue',
  '3': 'orange',
  '4': 'volcano',
  '5': 'magenta',
}

const categories = ref<{ id: string; name: string }[]>([])
const tags = ref<{ id: string; name: string }[]>([])

const query = reactive({
  title: '',
  difficulty: undefined as string | undefined,
  category_id: undefined as string | undefined,
  tag: undefined as string | undefined,
})
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])

const columns = [
  { title: '状态', dataIndex: 'solved', width: 72 },
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'title' },
  { title: '难度', dataIndex: 'difficulty', width: 90 },
  { title: '通过/提交', dataIndex: 'rate', width: 120 },
  { title: '标签', dataIndex: 'tags', width: 200 },
]

async function loadMeta() {
  try {
    const [cats, tagResp] = await Promise.all([listCategories(), listTags()])
    categories.value = (cats.items || []).map((c: any) => ({
      id: String(c.id),
      name: c.name,
    }))
    tags.value = (tagResp.items || []).map((t: any) => ({
      id: String(t.id),
      name: t.name,
    }))
  } catch {
    // 选项失败不阻断列表
  }
}

/** 按当前筛选条件向后端拉取题目分页。 */
async function loadData() {
  loading.value = true
  try {
    const resp = await pageProblem({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      title: query.title || undefined,
      difficulty: query.difficulty,
      category_id: query.category_id,
      tag: query.tag,
    })
    items.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题库失败')
  } finally {
    loading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  loadData()
}

function selectCategory(id?: string) {
  query.category_id = id
  onSearch()
}

function selectTag(name?: string) {
  query.tag = name
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function openDetail(record: any) {
  router.push(`/problems/${record.id}`)
}

function acceptRate(record: any) {
  const sub = Number(record.submit_count || 0)
  const ac = Number(record.accept_count || 0)
  if (!sub) return '-'
  return `${ac}/${sub} (${Math.round((ac * 100) / sub)}%)`
}

onMounted(async () => {
  await loadMeta()
  await loadData()
})
</script>

<template>
  <div class="oj-page">
    <div class="layout">
      <div class="main">
        <ACard size="small" title="分类" variant="outlined">
          <div class="category-bar">
            <ATag
              :color="!query.category_id ? 'blue' : undefined"
              style="cursor: pointer"
              @click="selectCategory(undefined)"
            >
              全部
            </ATag>
            <ATag
              v-for="c in categories"
              :key="c.id"
              :color="query.category_id === c.id ? 'blue' : undefined"
              style="cursor: pointer"
              @click="selectCategory(c.id)"
            >
              {{ c.name }}
            </ATag>
          </div>
        </ACard>

        <ACard title="题库" variant="outlined">
          <template #extra>
            <div class="toolbar-filters">
              <ASelect
                v-model:value="query.difficulty"
                allow-clear
                placeholder="难度"
                style="width: 140px"
                :options="difficultyOptions"
                @change="onSearch"
              />
              <AInputSearch
                v-model:value="query.title"
                placeholder="搜索标题"
                allow-clear
                style="width: 240px"
                @search="onSearch"
              />
            </div>
          </template>

          <ATable
            :columns="columns"
            :data-source="items"
            :loading="loading"
            row-key="id"
            size="middle"
            :pagination="false"
            :scroll="{ x: 840 }"
            class="problem-table"
            :custom-row="(record: any) => ({ onClick: () => openDetail(record) })"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.dataIndex === 'title'">
                <a class="title-link" @click.prevent="openDetail(record)">{{ record.title }}</a>
              </template>
              <template v-else-if="column.dataIndex === 'difficulty'">
                <ATag :color="difficultyColor[record.difficulty] || 'default'">
                  {{ difficultyLabel[record.difficulty] || record.difficulty || '-' }}
                </ATag>
              </template>
              <template v-else-if="column.dataIndex === 'rate'">
                {{ acceptRate(record) }}
              </template>
              <template v-else-if="column.dataIndex === 'solved'">
                <ATooltip v-if="record.solved === '1'" title="已正式通过">
                  <span class="solved-check" aria-label="已通过">
                    <IconParkCheckSmall />
                  </span>
                </ATooltip>
                <span v-else class="solved-muted">-</span>
              </template>
              <template v-else-if="column.dataIndex === 'tags'">
                <ASpace :size="4" wrap>
                  <ATag
                    v-for="t in record.tags || []"
                    :key="t"
                    style="cursor: pointer; margin-inline-end: 0"
                    @click.stop="selectTag(t)"
                  >
                    {{ t }}
                  </ATag>
                </ASpace>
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

      <div class="side-col">
        <ACard class="side-card" title="刷题日历" size="small" variant="outlined">
          <PracticeCalendar />
        </ACard>
        <ACard class="side-card" title="标签" size="small" variant="outlined">
          <div class="tag-list">
            <ATag
              :color="!query.tag ? 'blue' : undefined"
              style="cursor: pointer"
              @click="selectTag(undefined)"
            >
              全部
            </ATag>
            <ATag
              v-for="t in tags"
              :key="t.id"
              :color="query.tag === t.name ? 'blue' : undefined"
              style="cursor: pointer"
              @click="selectTag(t.name)"
            >
              {{ t.name }}
            </ATag>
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
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 16px;
  align-items: start;
}
.main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.side-col {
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
.category-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.title-link {
  color: inherit;
  font-weight: 500;
}
.solved-check {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  color: #52c41a;
  font-size: 20px;
}
.solved-muted {
  color: rgb(0 0 0 / 30%);
}
.title-link:hover {
  color: #1677ff;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
.problem-table :deep(.ant-table-row) {
  cursor: pointer;
}
.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
@media (max-width: 900px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>
