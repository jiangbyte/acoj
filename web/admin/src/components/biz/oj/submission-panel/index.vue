<script setup lang="ts">
/**
 * 提交列表面板：可锁定竞赛维度，供竞赛管理与全局提交页复用。
 */
import { LANGUAGE_OPTIONS } from '@/lib/oj/languages'
import { normalizeVerdict, verdictColor, verdictLabel } from '@/lib/oj/verdict'
import { message, Modal } from 'antdv-next'
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { getSubmissionDetail, pageSubmission, rejudgeSubmission } from '@/api/biz/oj-problem'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import { CodeEditor } from '@/lib/code-editor'
import { withEllipsisColumns } from '@/lib/ui/table'

const props = defineProps<{
  /** 锁定竞赛 ID 时只查该赛提交，并隐藏竞赛/来源筛选项 */
  contestId?: string
}>()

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
const languageOptions = LANGUAGE_OPTIONS
const submitKindOptions = [
  { label: '正式', value: 'formal' },
  { label: '测试', value: 'sample' },
  { label: '调试', value: 'debug' },
]
const submitKindLabel: Record<string, string> = {
  formal: '正式',
  sample: '测试',
  debug: '调试',
}

const defaultQuery = {
  user_id: '',
  problem_id: '',
  language: undefined as string | undefined,
  verdict: undefined as string | undefined,
  submit_kind: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const selectedKeys = ref<string[]>([])
const rejudging = ref(false)

const columns = withEllipsisColumns([
  { title: 'ID', dataIndex: 'id', width: 90 },
  { title: '用户', dataIndex: 'user_id', width: 100 },
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'problem_title', width: 160 },
  { title: '类型', dataIndex: 'submit_kind', width: 80 },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '结果', dataIndex: 'verdict', width: 120 },
  { title: '时间(ms)', dataIndex: 'time_ms', width: 90 },
  { title: '内存(KB)', dataIndex: 'memory_kb', width: 100 },
  { title: '提交时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 140, fixed: 'right' as const },
])

const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedKeys.value = keys.map(String)
  },
}))

async function loadData() {
  if (props.contestId != null && !props.contestId) {
    tableData.value = []
    total.value = 0
    return
  }
  tableLoading.value = true
  try {
    const resp = await pageSubmission({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      contest_id: props.contestId || undefined,
      user_id: queryForm.user_id || undefined,
      problem_id: queryForm.problem_id || undefined,
      language: queryForm.language,
      verdict: queryForm.verdict,
      submit_kind: queryForm.submit_kind,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
    selectedKeys.value = []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载提交失败')
  } finally {
    tableLoading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  void loadData()
}

function onReset() {
  Object.assign(queryForm, defaultQuery)
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  void loadData()
}

const drawerOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<any>(null)
const cases = ref<any[]>([])

async function openDetail(record: any) {
  drawerOpen.value = true
  detailLoading.value = true
  detail.value = null
  cases.value = []
  try {
    const resp = await getSubmissionDetail(record.id)
    detail.value = resp.submission
    cases.value = resp.cases || []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载详情失败')
  } finally {
    detailLoading.value = false
  }
}

function confirmRejudge(ids: string[]) {
  if (!ids.length) {
    message.warning('请先选择提交')
    return
  }
  Modal.confirm({
    title: '确认重测',
    content: `将对选中的 ${ids.length} 条提交重新入队判题，是否继续？`,
    async onOk() {
      rejudging.value = true
      try {
        await rejudgeSubmission(ids)
        message.success('已提交重测')
        if (drawerOpen.value && detail.value && ids.includes(String(detail.value.id))) {
          await openDetail({ id: detail.value.id })
        }
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '重测失败')
        throw e
      } finally {
        rejudging.value = false
      }
    },
  })
}

watch(
  () => props.contestId,
  () => {
    pageNum.value = 1
    void loadData()
  },
)

onMounted(() => {
  void loadData()
})

defineExpose({ reload: loadData })
</script>

<template>
  <div class="sub-panel">
    <div class="sub-toolbar">
      <div class="sub-filters">
        <AInput
          v-model:value="queryForm.user_id"
          placeholder="用户 ID"
          allow-clear
          style="width: 130px"
          @press-enter="onSearch"
        />
        <AInput
          v-model:value="queryForm.problem_id"
          placeholder="题目 ID"
          allow-clear
          style="width: 130px"
          @press-enter="onSearch"
        />
        <ASelect
          v-model:value="queryForm.language"
          allow-clear
          placeholder="语言"
          style="width: 120px"
          :options="languageOptions"
        />
        <ASelect
          v-model:value="queryForm.verdict"
          allow-clear
          placeholder="结果"
          style="width: 130px"
          :options="verdictOptions"
        />
        <ASelect
          v-model:value="queryForm.submit_kind"
          allow-clear
          placeholder="类型"
          style="width: 110px"
          :options="submitKindOptions"
        />
        <AButton type="primary" @click="onSearch">查询</AButton>
        <AButton @click="onReset">重置</AButton>
      </div>
      <ASpace>
        <AButton
          v-privilege="'oj:submission:rejudge'"
          type="primary"
          :disabled="!selectedKeys.length"
          :loading="rejudging"
          @click="confirmRejudge(selectedKeys)"
        >
          批量重测
        </AButton>
        <AButton type="text" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </ASpace>
    </div>

    <ATable
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading"
      :row-selection="rowSelection"
      row-key="id"
      size="small"
      bordered
      :pagination="false"
      :scroll="{ x: 1100 }"
    >
      <template #bodyCell="slotProps">
        <template v-if="slotProps?.column?.dataIndex === 'problem_title'">
          <EllipsisText :text="slotProps.record.problem_title" />
        </template>
        <template v-else-if="slotProps?.column?.dataIndex === 'submit_kind'">
          <ATag :color="slotProps.record.submit_kind === 'sample' ? 'orange' : 'blue'">
            {{
              submitKindLabel[slotProps.record.submit_kind] ||
              slotProps.record.submit_kind ||
              '正式'
            }}
          </ATag>
        </template>
        <template v-else-if="slotProps?.column?.dataIndex === 'verdict'">
          <ATag
            :color="
              verdictColor(normalizeVerdict(slotProps.record.status, slotProps.record.verdict))
            "
          >
            {{ verdictLabel(normalizeVerdict(slotProps.record.status, slotProps.record.verdict)) }}
          </ATag>
        </template>
        <template v-else-if="slotProps?.column?.dataIndex === 'action'">
          <AButton
            v-privilege="'oj:submission:detail'"
            type="link"
            size="small"
            @click="openDetail(slotProps.record)"
          >
            详情
          </AButton>
          <AButton
            v-privilege="'oj:submission:rejudge'"
            type="link"
            size="small"
            @click="confirmRejudge([slotProps.record.id])"
          >
            重测
          </AButton>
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

    <ADrawer v-model:open="drawerOpen" title="提交详情" width="720" destroy-on-hidden>
      <template #extra>
        <AButton
          v-if="detail"
          v-privilege="'oj:submission:rejudge'"
          type="primary"
          size="small"
          :loading="rejudging"
          @click="confirmRejudge([detail.id])"
        >
          重测
        </AButton>
      </template>
      <ASpin :spinning="detailLoading">
        <template v-if="detail">
          <ADescriptions bordered size="small" :column="2">
            <ADescriptionsItem label="ID">{{ detail.id }}</ADescriptionsItem>
            <ADescriptionsItem label="用户">{{ detail.user_id }}</ADescriptionsItem>
            <ADescriptionsItem label="题目">
              {{ detail.problem_key }} {{ detail.problem_title }}
            </ADescriptionsItem>
            <ADescriptionsItem label="语言">{{ detail.language }}</ADescriptionsItem>
            <ADescriptionsItem label="类型">
              <ATag :color="detail.submit_kind === 'sample' ? 'orange' : 'blue'">
                {{ submitKindLabel[detail.submit_kind] || detail.submit_kind || '正式' }}
              </ATag>
            </ADescriptionsItem>
            <ADescriptionsItem label="结果">
              <ATag :color="verdictColor(normalizeVerdict(detail.status, detail.verdict))">
                {{ verdictLabel(normalizeVerdict(detail.status, detail.verdict)) }}
              </ATag>
            </ADescriptionsItem>
            <ADescriptionsItem label="通过">
              {{ detail.pass_count }}/{{ detail.total_count }}
            </ADescriptionsItem>
            <ADescriptionsItem label="时间">{{ detail.time_ms }} ms</ADescriptionsItem>
            <ADescriptionsItem label="内存">{{ detail.memory_kb }} KB</ADescriptionsItem>
          </ADescriptions>

          <div class="block-title">源码</div>
          <div class="source-viewer">
            <CodeEditor
              :model-value="detail.source_code || ''"
              :language="detail.language || 'cpp'"
              readonly
              bordered
              theme="vs-dark"
            />
          </div>

          <div class="block-title">测点摘要</div>
          <ATable
            size="small"
            bordered
            :pagination="false"
            :data-source="cases"
            row-key="case_key"
            :columns="[
              { title: '#', dataIndex: 'case_key', width: 80 },
              { title: '结果', dataIndex: 'verdict', width: 120 },
              { title: '时间(ms)', dataIndex: 'time_ms', width: 100 },
              { title: '内存(KB)', dataIndex: 'memory_kb', width: 100 },
              { title: '信息', dataIndex: 'message' },
            ]"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.dataIndex === 'verdict'">
                <ATag :color="verdictColor(record.verdict)">{{
                  verdictLabel(record.verdict)
                }}</ATag>
              </template>
            </template>
          </ATable>
        </template>
      </ASpin>
    </ADrawer>
  </div>
</template>

<style scoped>
.sub-panel {
  width: 100%;
  padding: 8px 4px 16px;
}
.sub-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.sub-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
.block-title {
  margin: 16px 0 8px;
  font-weight: 600;
}
.source-viewer {
  max-height: 320px;
  height: 320px;
}
</style>
