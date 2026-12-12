<script setup lang="ts">
/**
 * 管理端提交查询与测点摘要。
 */
import { LANGUAGE_OPTIONS } from '@/lib/oj/languages'
import { normalizeVerdict, verdictColor, verdictLabel } from '@/lib/oj/verdict'
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref } from 'vue'

import { getSubmissionDetail, pageSubmission, rejudgeSubmission } from '@/api/biz/oj-problem'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { CodeEditor } from '@/lib/code-editor'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'OjSubmission' })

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
const sourceOptions = [
  { label: '题目提交', value: 'problem' },
  { label: '竞赛提交', value: 'contest' },
]
const sourceLabel: Record<string, string> = {
  problem: '题目',
  contest: '竞赛',
}

const defaultQuery = {
  user_id: '',
  problem_id: '',
  contest_id: '',
  language: undefined as string | undefined,
  verdict: undefined as string | undefined,
  submit_kind: undefined as string | undefined,
  source: undefined as string | undefined,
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
  { title: '用户', dataIndex: 'username', width: 200 },
  { title: '用户 ID', dataIndex: 'user_id', width: 100 },
  { title: '题号', dataIndex: 'problem_key', width: 110 },
  { title: '标题', dataIndex: 'problem_title', width: 180 },
  { title: '来源', dataIndex: 'source', width: 80 },
  { title: '竞赛名称', dataIndex: 'contest_title', width: 180 },
  { title: '类型', dataIndex: 'submit_kind', width: 80 },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '结果', dataIndex: 'verdict', width: 140 },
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
  tableLoading.value = true
  try {
    const resp = await pageSubmission({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      user_id: queryForm.user_id || undefined,
      problem_id: queryForm.problem_id || undefined,
      contest_id: queryForm.contest_id || undefined,
      language: queryForm.language,
      verdict: queryForm.verdict,
      submit_kind: queryForm.submit_kind,
      source: queryForm.source,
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
  loadData()
}

function onReset() {
  Object.assign(queryForm, defaultQuery)
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function userDisplayName(nickname?: string, username?: string) {
  const name = (nickname || '').trim()
  const account = (username || '').trim()
  if (name && account) return `${name} (@${account})`
  if (name) return name
  if (account) return `@${account}`
  return '未设置昵称'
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

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="用户 ID">
        <AInput
          v-model:value="queryForm.user_id"
          allow-clear
          style="width: 140px"
          placeholder="请输入用户 ID"
        />
      </AFormItem>
      <AFormItem label="题目 ID">
        <AInput
          v-model:value="queryForm.problem_id"
          allow-clear
          style="width: 140px"
          placeholder="请输入题目 ID"
        />
      </AFormItem>
      <AFormItem label="竞赛 ID">
        <AInput
          v-model:value="queryForm.contest_id"
          allow-clear
          style="width: 140px"
          placeholder="请输入竞赛 ID"
        />
      </AFormItem>
      <AFormItem label="来源">
        <ASelect
          v-model:value="queryForm.source"
          allow-clear
          style="width: 120px"
          :options="sourceOptions"
          placeholder="请选择来源"
        />
      </AFormItem>
      <AFormItem label="语言">
        <ASelect
          v-model:value="queryForm.language"
          allow-clear
          style="width: 120px"
          :options="languageOptions"
          placeholder="请选择语言"
        />
      </AFormItem>
      <AFormItem label="结果">
        <ASelect
          v-model:value="queryForm.verdict"
          allow-clear
          style="width: 140px"
          :options="verdictOptions"
          placeholder="请选择结果"
        />
      </AFormItem>
      <AFormItem label="类型">
        <ASelect
          v-model:value="queryForm.submit_kind"
          allow-clear
          style="width: 120px"
          :options="submitKindOptions"
          placeholder="请选择提交类型"
        />
      </AFormItem>
    </PageSearch>

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading"
      :row-selection="rowSelection"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton
          v-privilege="'oj:submission:rejudge'"
          type="primary"
          :disabled="!selectedKeys.length"
          :loading="rejudging"
          @click="confirmRejudge(selectedKeys)"
        >
          批量重测
        </AButton>
      </template>
      <template #toolbarRight>
        <AButton type="text" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'username'">
          <span class="user-display" :title="userDisplayName(record.nickname, record.username)">
            {{ record.nickname || '未设置昵称' }}
            <span v-if="record.username" class="user-account">
              (<span class="user-username">@{{ record.username }}</span
              >)
            </span>
          </span>
        </template>
        <template v-else-if="column.dataIndex === 'problem_title'">
          <EllipsisText :text="record.problem_title" />
        </template>
        <template v-else-if="column.dataIndex === 'source'">
          <ATag :color="record.source === 'contest' ? 'purple' : 'default'">
            {{ sourceLabel[record.source] || '题目' }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'contest_title'">
          <EllipsisText :text="record.contest_title" empty="-" />
        </template>
        <template v-else-if="column.dataIndex === 'submit_kind'">
          <ATag :color="record.submit_kind === 'sample' ? 'orange' : 'blue'">
            {{ submitKindLabel[record.submit_kind] || record.submit_kind || '正式' }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'verdict'">
          <ATag :color="verdictColor(normalizeVerdict(record.status, record.verdict))">
            {{ verdictLabel(normalizeVerdict(record.status, record.verdict)) }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-privilege="'oj:submission:detail'"
            type="link"
            size="small"
            @click="openDetail(record)"
          >
            详情
          </AButton>
          <AButton
            v-privilege="'oj:submission:rejudge'"
            type="link"
            size="small"
            @click="confirmRejudge([record.id])"
          >
            重测
          </AButton>
        </template>
      </template>
    </PageTable>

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
            <ADescriptionsItem label="用户">
              <span>
                {{ detail.nickname || '未设置昵称' }}
                <span v-if="detail.username" class="user-account">
                  (<span class="user-username">@{{ detail.username }}</span
                  >)
                </span>
              </span>
            </ADescriptionsItem>
            <ADescriptionsItem label="用户 ID">{{ detail.user_id }}</ADescriptionsItem>
            <ADescriptionsItem label="题目">
              {{ detail.problem_key }} {{ detail.problem_title }}
            </ADescriptionsItem>
            <ADescriptionsItem label="来源">
              <ATag :color="detail.source === 'contest' ? 'purple' : 'default'">
                {{ sourceLabel[detail.source] || '题目' }}
              </ATag>
              <template v-if="detail.source === 'contest'">
                #{{ detail.contest_id }} {{ detail.contest_title || '' }}
              </template>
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
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  gap: 10px;
}
.block-title {
  margin: 16px 0 8px;
  font-weight: 600;
}
.source-viewer {
  max-height: 320px;
  height: 320px;
}
.user-display {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.user-username {
  color: #1677ff;
}
.user-account {
  margin-left: 4px;
}
</style>
