<script setup lang="ts">
/**
 * 题目分页选择器：弹层内按题号/标题搜索，走服务端分页，选中后回填。
 */
import { message } from 'antdv-next'
import { computed, ref, watch } from 'vue'

import { pageProblem } from '@/api/biz/oj-problem'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import { withEllipsisColumns } from '@/lib/table'

export type ProblemPickerValue = {
  id: string
  problem_key: string
  title: string
}

const props = withDefaults(
  defineProps<{
    value?: string
    /** 已选项展示文案；父级有题号/标题时传入，避免再查详情 */
    label?: string
    placeholder?: string
    disabled?: boolean
    /** 不可再选的题目 ID（如已组入其他行） */
    excludeIds?: string[]
  }>(),
  {
    value: '',
    label: '',
    placeholder: '选择题目',
    disabled: false,
    excludeIds: () => [],
  },
)

const emit = defineEmits<{
  'update:value': [string]
  change: [ProblemPickerValue | null]
}>()

const open = ref(false)
const loading = ref(false)
const keyword = ref('')
const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const rows = ref<any[]>([])
const displayLabel = ref('')

const excludeSet = computed(() => new Set((props.excludeIds || []).map(String)))

const columns = withEllipsisColumns([
  { title: '题号', dataIndex: 'problem_key', width: 120 },
  { title: '标题', dataIndex: 'title' },
  { title: '难度', dataIndex: 'difficulty', width: 80 },
  { title: '可见性', dataIndex: 'visibility', width: 80 },
  { title: '操作', dataIndex: 'action', width: 80, fixed: 'right' as const },
])

const difficultyLabel: Record<string, string> = {
  '1': '入门',
  '2': '普及',
  '3': '提高',
  '4': '省选',
  '5': 'NOI',
}
const visibilityLabel: Record<string, string> = {
  '0': '公开',
  '1': '私有',
}

watch(
  () => props.label,
  (v) => {
    if (v) displayLabel.value = v
  },
  { immediate: true },
)

watch(
  () => props.value,
  (v) => {
    if (!v) displayLabel.value = ''
  },
)

/** 打开弹层并拉取第一页。 */
function openPicker() {
  if (props.disabled) return
  open.value = true
  pageNum.value = 1
  void loadData()
}

/** 单框搜索：像题号则走 problem_key，否则走 title（后端为 AND，不可同时传）。 */
function buildSearchParams(kw: string) {
  if (!kw) return {}
  if (/^[A-Za-z]*\d[\w-]*$/.test(kw)) {
    return { problem_key: kw }
  }
  return { title: kw }
}

/** 按当前关键词向后端分页拉题。 */
async function loadData() {
  loading.value = true
  try {
    // 1. 组装分页与搜索条件
    // 组题仅可选已发布（公开/私有均可），排除草稿与下线
    const resp = await pageProblem({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      status: '1',
      ...buildSearchParams(keyword.value.trim()),
    })
    // 2. 直接展示本页；已组入行在操作列禁用，避免破坏分页 total
    rows.value = resp.items || []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题目失败')
    rows.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  void loadData()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  void loadData()
}

function pick(record: any) {
  const id = String(record.id)
  const problem_key = String(record.problem_key || '')
  const title = String(record.title || '')
  displayLabel.value = `${problem_key} ${title}`.trim()
  emit('update:value', id)
  emit('change', { id, problem_key, title })
  open.value = false
}

function clear() {
  displayLabel.value = ''
  emit('update:value', '')
  emit('change', null)
}
</script>

<template>
  <div class="problem-picker">
    <AInput
      :value="displayLabel"
      :placeholder="placeholder"
      readonly
      :disabled="disabled"
      allow-clear
      class="picker-input"
      @click="openPicker"
      @clear="clear"
    >
      <template #suffix>
        <AButton type="link" size="small" :disabled="disabled" @click.stop="openPicker">
          选择
        </AButton>
      </template>
    </AInput>

    <AModal
      v-model:open="open"
      title="选择题目"
      width="820px"
      :footer="null"
      destroy-on-hidden
    >
      <div class="picker-toolbar">
        <AInputSearch
          v-model:value="keyword"
          allow-clear
          placeholder="搜索题号 / 标题"
          style="width: 280px"
          @search="onSearch"
        />
        <AButton @click="onSearch">查询</AButton>
      </div>

      <ATable
        :columns="columns"
        :data-source="rows"
        :loading="loading"
        row-key="id"
        size="small"
        bordered
        :pagination="false"
        :scroll="{ y: 360 }"
        :custom-row="(record: any) => ({ onDblclick: () => pick(record) })"
      >
        <template #bodyCell="slotProps">
          <template v-if="slotProps?.column?.dataIndex === 'title'">
            <EllipsisText :text="slotProps.record.title" />
          </template>
          <template v-else-if="slotProps?.column?.dataIndex === 'difficulty'">
            {{ difficultyLabel[slotProps.record.difficulty] || slotProps.record.difficulty || '-' }}
          </template>
          <template v-else-if="slotProps?.column?.dataIndex === 'visibility'">
            {{ visibilityLabel[slotProps.record.visibility] || '公开' }}
          </template>
          <template v-else-if="slotProps?.column?.dataIndex === 'action'">
            <AButton
              type="link"
              size="small"
              :disabled="excludeSet.has(String(slotProps.record.id))"
              @click="pick(slotProps.record)"
            >
              {{ excludeSet.has(String(slotProps.record.id)) ? '已选' : '选择' }}
            </AButton>
          </template>
        </template>
      </ATable>

      <div class="picker-pager">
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
    </AModal>
  </div>
</template>

<style scoped>
.problem-picker {
  width: 100%;
}
.picker-input {
  cursor: pointer;
}
.picker-toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}
.picker-pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
