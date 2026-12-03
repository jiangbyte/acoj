<script setup lang="ts">
/**
 * 竞赛编辑整页：布局对齐题目编辑（Card + Tabs + 底栏）。
 */
import { message, Modal } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  bindContestProblems,
  endContest,
  forceUnregister,
  getContestDetail,
  inviteContestUsers,
  pageContestRank,
  pageContestRegistration,
  publishContest,
  updateContest,
} from '@/api/biz/oj-contest'
import { pageBizUser } from '@/api/biz/user'
import ProblemPicker, {
  type ProblemPickerValue,
} from '@/components/biz/oj/problem-picker/index.vue'
import SubmissionPanel from '@/components/biz/oj/submission-panel/index.vue'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import { withEllipsisColumns } from '@/lib/table'

const DATETIME_FMT = 'YYYY-MM-DD HH:mm:ss'

defineOptions({ name: 'OjContestEdit' })

const route = useRoute()
const router = useRouter()
const contestId = computed(() => String(route.query.id || ''))
const pageTitle = computed(() => (detail.value?.title ? `编辑竞赛 · ${detail.value.title}` : '编辑竞赛'))
const activeTab = ref('basic')
const loading = ref(false)
const saving = ref(false)
const binding = ref(false)
const detail = ref<any>(null)

const phaseText: Record<string, string> = {
  draft: '草稿',
  upcoming: '未开始',
  running: '进行中',
  ended: '已结束',
}
const phaseColor: Record<string, string> = {
  draft: 'default',
  upcoming: 'blue',
  running: 'green',
  ended: 'default',
}
const modeOptions = [
  { label: 'ACM', value: 'acm' },
  { label: 'OI', value: 'oi' },
  { label: '作业', value: 'homework' },
]
const registerOptions = [
  { label: '公开报名', value: '0' },
  { label: '密码报名', value: '1' },
]
const visibilityOptions = [
  { label: '公开', value: '0' },
  { label: '私有', value: '1' },
]
const oiPolicyOptions = [
  { label: '最后一次', value: 'last' },
  { label: '最高分', value: 'best' },
]

const formRef = ref()
const form = reactive({
  title: '',
  mode: 'acm',
  description: '',
  start_at: '',
  end_at: '',
  register_type: '0',
  register_password: '',
  visibility: '0',
  freeze_minutes: '0',
  penalty_minutes: '20',
  oi_score_policy: 'last',
})

const problems = ref<any[]>([])
let problemRowSeq = 0

const problemColumns = withEllipsisColumns([
  { title: '赛内题号', dataIndex: 'label', width: 100 },
  { title: '题目', dataIndex: 'problem_id', width: 420 },
  { title: '分值', dataIndex: 'score', width: 100 },
  { title: '操作', dataIndex: 'action', width: 90, fixed: 'right' as const },
])

/** 某行之外已选题目，供选择器禁用重复项。 */
function excludeIdsFor(row: any) {
  return problems.value
    .filter((p) => p !== row && p.problem_id)
    .map((p) => String(p.problem_id))
}

async function loadDetail() {
  if (!contestId.value) return
  loading.value = true
  try {
    const d = await getContestDetail(contestId.value)
    detail.value = d
    Object.assign(form, {
      title: d.title || '',
      mode: d.mode || 'acm',
      description: d.description || '',
      start_at: d.start_at || '',
      end_at: d.end_at || '',
      register_type: d.register_type || '0',
      register_password: d.register_password || '',
      visibility: d.visibility || '0',
      freeze_minutes: d.freeze_minutes || '0',
      penalty_minutes: d.penalty_minutes || '20',
      oi_score_policy: d.oi_score_policy || 'last',
    })
    problems.value = (d.problems || []).map((p: any, idx: number) => ({
      _key: `p-${p.id || idx}-${++problemRowSeq}`,
      problem_id: p.problem_id,
      problem_key: p.problem_key,
      problem_title: p.problem_title,
      label: p.label || String.fromCharCode(65 + idx),
      score: p.score || '100',
      sort: p.sort || String(idx),
    }))
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载竞赛失败')
  } finally {
    loading.value = false
  }
}

async function saveBasic() {
  try {
    await formRef.value?.validate()
  } catch {
    activeTab.value = 'basic'
    return
  }
  saving.value = true
  try {
    await updateContest({ id: contestId.value, ...form })
    message.success('保存成功')
    await loadDetail()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    saving.value = false
  }
}

function addProblemRow() {
  const idx = problems.value.length
  problems.value.push({
    _key: `new-${++problemRowSeq}`,
    problem_id: undefined,
    problem_key: '',
    problem_title: '',
    label: String.fromCharCode(65 + idx),
    score: '100',
    sort: String(idx),
  })
}

function removeProblemRow(index: number) {
  problems.value.splice(index, 1)
}

function onPickProblem(row: any, picked: ProblemPickerValue | null) {
  if (!picked) {
    row.problem_id = undefined
    row.problem_key = ''
    row.problem_title = ''
    return
  }
  row.problem_id = picked.id
  row.problem_key = picked.problem_key
  row.problem_title = picked.title
}

function problemLabel(row: any) {
  if (!row.problem_id) return ''
  return `${row.problem_key || ''} ${row.problem_title || ''}`.trim()
}

async function saveProblems() {
  const payload = problems.value
    .filter((p) => p.problem_id)
    .map((p, idx) => ({
      problem_id: p.problem_id,
      label: p.label || String.fromCharCode(65 + idx),
      score: p.score || '100',
      sort: String(idx),
    }))
  binding.value = true
  try {
    await bindContestProblems({ contest_id: contestId.value, problems: payload })
    message.success('组题已保存')
    await loadDetail()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    binding.value = false
  }
}

const regPage = ref(1)
const regSize = ref(10)
const regTotal = ref(0)
const regRows = ref<any[]>([])
const regLoading = ref(false)
const regColumns = withEllipsisColumns([
  { title: '用户', dataIndex: 'username', width: 140 },
  { title: '昵称', dataIndex: 'nickname', width: 140 },
  { title: '报名时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 100, fixed: 'right' as const },
])

async function loadRegs() {
  regLoading.value = true
  try {
    const resp = await pageContestRegistration({
      contest_id: contestId.value,
      page: String(regPage.value),
      page_size: String(regSize.value),
    })
    regRows.value = resp.items || []
    regTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载报名失败')
  } finally {
    regLoading.value = false
  }
}

function onRegPageChange(page: number, size: number) {
  regPage.value = page
  regSize.value = size
  loadRegs()
}

function onUnreg(row: any) {
  Modal.confirm({
    title: '强制退赛',
    content: `确认移除用户 ${row.username || row.nickname || row.user_id}？`,
    okType: 'danger',
    onOk: async () => {
      try {
        await forceUnregister({ contest_id: contestId.value, user_id: row.user_id })
        message.success('已退赛')
        await loadRegs()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '操作失败')
        throw e
      }
    },
  })
}

const inviteOpen = ref(false)
const inviteLoading = ref(false)
const inviteSubmitting = ref(false)
const inviteKeyword = ref('')
const invitePage = ref(1)
const inviteSize = ref(10)
const inviteTotal = ref(0)
const inviteRows = ref<any[]>([])
const inviteSelected = ref<string[]>([])
const inviteColumns = withEllipsisColumns([
  { title: '用户名', dataIndex: 'username', width: 140 },
  { title: '昵称', dataIndex: 'nickname', width: 140 },
  { title: '状态', dataIndex: 'status', width: 80 },
])

async function loadInviteUsers() {
  inviteLoading.value = true
  try {
    const resp = await pageBizUser({
      page: String(invitePage.value),
      page_size: String(inviteSize.value),
      username: inviteKeyword.value.trim() || undefined,
      status: '1',
    })
    inviteRows.value = resp.items || []
    inviteTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载用户失败')
  } finally {
    inviteLoading.value = false
  }
}

function openInvite() {
  inviteKeyword.value = ''
  invitePage.value = 1
  inviteSelected.value = []
  inviteOpen.value = true
  void loadInviteUsers()
}

function onInviteSearch() {
  invitePage.value = 1
  inviteSelected.value = []
  void loadInviteUsers()
}

function onInvitePageChange(page: number, size: number) {
  invitePage.value = page
  inviteSize.value = size
  void loadInviteUsers()
}

const inviteRowSelection = computed(() => ({
  selectedRowKeys: inviteSelected.value,
  onChange: (keys: (string | number)[]) => {
    inviteSelected.value = keys.map(String)
  },
}))

async function submitInvite() {
  if (!inviteSelected.value.length) {
    message.warning('请选择要邀请的用户')
    return
  }
  inviteSubmitting.value = true
  try {
    const resp = await inviteContestUsers({
      contest_id: contestId.value,
      user_ids: inviteSelected.value,
    })
    message.success(`已邀请 ${resp.invited || inviteSelected.value.length} 人`)
    inviteOpen.value = false
    await loadRegs()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '邀请失败')
  } finally {
    inviteSubmitting.value = false
  }
}

const rankPage = ref(1)
const rankSize = ref(20)
const rankTotal = ref(0)
const rankRows = ref<any[]>([])
const rankLabels = ref<string[]>([])
const rankMeta = ref({ mode: '', frozen: '0', freeze_at: '' })
const rankLoading = ref(false)

const rankColumns = computed(() =>
  withEllipsisColumns([
    { title: '#', dataIndex: 'rank', width: 60 },
    { title: '选手', dataIndex: 'nickname', width: 140 },
    { title: '通过', dataIndex: 'solved', width: 70 },
    { title: '罚时/用时', dataIndex: 'penalty', width: 110 },
    { title: '总分', dataIndex: 'score', width: 80 },
    ...rankLabels.value.map((lb) => ({ title: lb, dataIndex: `cell_${lb}`, width: 100 })),
  ]),
)

function cellText(record: any, label: string) {
  const cell = (record.cells || []).find((c: any) => c.label === label)
  if (!cell) return '-'
  const score = cell.score && cell.score !== '0' ? `/${cell.score}` : ''
  return `${cell.verdict || '-'}${score}`
}

async function loadRank() {
  rankLoading.value = true
  try {
    const resp = await pageContestRank({
      contest_id: contestId.value,
      page: String(rankPage.value),
      page_size: String(rankSize.value),
    })
    rankLabels.value = resp.problem_labels || []
    rankRows.value = (resp.items || []).map((row: any) => {
      const mapped: any = { ...row }
      for (const lb of rankLabels.value) {
        mapped[`cell_${lb}`] = cellText(row, lb)
      }
      return mapped
    })
    rankTotal.value = Number(resp.total || 0)
    rankMeta.value = {
      mode: resp.mode || '',
      frozen: resp.frozen || '0',
      freeze_at: resp.freeze_at || '',
    }
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载榜单失败')
  } finally {
    rankLoading.value = false
  }
}

function onRankPageChange(page: number, size: number) {
  rankPage.value = page
  rankSize.value = size
  loadRank()
}

const subPanelRef = ref<InstanceType<typeof SubmissionPanel> | null>(null)

function onTabChange(key: string | number) {
  const k = String(key)
  activeTab.value = k
  if (k === 'reg') loadRegs()
  if (k === 'rank') loadRank()
  if (k === 'submissions') subPanelRef.value?.reload()
}

function onPublish() {
  Modal.confirm({
    title: '发布竞赛',
    content: '确认发布？发布前请确认已组题。',
    onOk: async () => {
      try {
        await publishContest(contestId.value)
        message.success('已发布')
        await loadDetail()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '发布失败')
        throw e
      }
    },
  })
}

function onEnd() {
  Modal.confirm({
    title: '结束竞赛',
    content: '确认结束？结束后将解封榜。',
    okType: 'danger',
    onOk: async () => {
      try {
        await endContest(contestId.value)
        message.success('已结束')
        await loadDetail()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '操作失败')
        throw e
      }
    },
  })
}

function goBack() {
  router.push('/oj/contest')
}

onMounted(async () => {
  if (!contestId.value) {
    message.error('缺少竞赛 ID')
    router.replace('/oj/contest')
    return
  }
  await loadDetail()
})
</script>

<template>
  <div v-if="contestId" class="page">
    <ASpin :spinning="loading" class="page-spin">
      <ACard variant="borderless" class="form-card">
        <div class="sec-form">
          <div class="sec-body">
            <div class="page-head">
              <div class="page-title-row">
                <div class="page-title">{{ pageTitle }}</div>
                <ATag v-if="detail" :color="phaseColor[detail.phase] || 'default'">
                  {{ phaseText[detail.phase] || detail.phase }}
                </ATag>
              </div>
            </div>

            <ATabs
              v-model:active-key="activeTab"
              class="top-tabs"
              tab-position="top"
              @change="onTabChange"
            >
              <ATabPane key="basic" tab="基础信息" force-render>
                <div class="panel">
                  <div class="section-title">基础信息</div>
                  <AForm ref="formRef" :model="form" layout="vertical">
                    <ARow :gutter="[16, 4]">
                      <ACol :xs="24" :md="12">
                        <AFormItem
                          label="标题"
                          name="title"
                          :rules="[{ required: true, message: '请输入标题' }]"
                        >
                          <AInput
                            v-model:value="form.title"
                            class="field-control"
                            :maxlength="128"
                            show-count
                            allow-clear
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem label="模式" name="mode">
                          <ASelect
                            v-model:value="form.mode"
                            class="field-control"
                            :options="modeOptions"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem
                          label="开始时间"
                          name="start_at"
                          :rules="[{ required: true, message: '请选择开始时间' }]"
                        >
                          <ADatePicker
                            v-model:value="form.start_at"
                            class="field-control"
                            show-time
                            :format="DATETIME_FMT"
                            :value-format="DATETIME_FMT"
                            placeholder="选择开始时间"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem
                          label="结束时间"
                          name="end_at"
                          :rules="[{ required: true, message: '请选择结束时间' }]"
                        >
                          <ADatePicker
                            v-model:value="form.end_at"
                            class="field-control"
                            show-time
                            :format="DATETIME_FMT"
                            :value-format="DATETIME_FMT"
                            placeholder="选择结束时间"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem label="可见性" name="visibility">
                          <ASelect
                            v-model:value="form.visibility"
                            class="field-control"
                            :options="visibilityOptions"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem label="报名方式" name="register_type">
                          <ASelect
                            v-model:value="form.register_type"
                            class="field-control"
                            :options="registerOptions"
                            :disabled="form.visibility === '1'"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol v-if="form.visibility !== '1' && form.register_type === '1'" :xs="24" :md="12">
                        <AFormItem label="报名密码" name="register_password">
                          <AInput
                            v-model:value="form.register_password"
                            class="field-control"
                            allow-clear
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem label="封榜分钟" name="freeze_minutes">
                          <AInput
                            v-model:value="form.freeze_minutes"
                            class="field-control"
                            placeholder="0 表示不封榜"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem label="ACM 罚时分钟" name="penalty_minutes">
                          <AInput v-model:value="form.penalty_minutes" class="field-control" />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :md="12">
                        <AFormItem label="OI 计分" name="oi_score_policy">
                          <ASelect
                            v-model:value="form.oi_score_policy"
                            class="field-control"
                            :options="oiPolicyOptions"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :span="24">
                        <AFormItem label="简介" name="description">
                          <ATextarea
                            v-model:value="form.description"
                            :rows="4"
                            class="field-wide"
                            allow-clear
                          />
                        </AFormItem>
                      </ACol>
                    </ARow>
                  </AForm>
                </div>
              </ATabPane>

              <ATabPane key="problems" tab="组题">
                <div class="panel">
                  <div class="section-title">组题</div>
                  <div class="tab-toolbar">
                    <ASpace>
                      <AButton @click="addProblemRow">添加题目</AButton>
                      <AButton
                        v-privilege="'oj:contest:problem-bind'"
                        type="primary"
                        :loading="binding"
                        @click="saveProblems"
                      >
                        保存组题
                      </AButton>
                    </ASpace>
                  </div>
                  <ATable
                    :columns="problemColumns"
                    :data-source="problems"
                    :pagination="false"
                    row-key="_key"
                    size="small"
                    bordered
                    :scroll="{ x: 720 }"
                  >
                    <template #bodyCell="slotProps">
                      <template v-if="slotProps?.column?.dataIndex === 'label'">
                        <AInput v-model:value="slotProps.record.label" style="width: 72px" />
                      </template>
                      <template v-else-if="slotProps?.column?.dataIndex === 'problem_id'">
                        <ProblemPicker
                          :value="slotProps.record.problem_id"
                          :label="problemLabel(slotProps.record)"
                          :exclude-ids="excludeIdsFor(slotProps.record)"
                          @update:value="(v) => (slotProps.record.problem_id = v || undefined)"
                          @change="(p) => onPickProblem(slotProps.record, p)"
                        />
                      </template>
                      <template v-else-if="slotProps?.column?.dataIndex === 'score'">
                        <AInput v-model:value="slotProps.record.score" style="width: 80px" />
                      </template>
                      <template v-else-if="slotProps?.column?.dataIndex === 'action'">
                        <AButton
                          type="link"
                          size="small"
                          danger
                          @click="removeProblemRow(slotProps.index)"
                        >
                          移除
                        </AButton>
                      </template>
                    </template>
                  </ATable>
                </div>
              </ATabPane>

              <ATabPane key="reg" tab="报名">
                <div class="panel">
                  <div class="section-head">
                    <div class="section-title" style="margin-bottom: 0">报名管理</div>
                    <ASpace>
                      <AButton
                        v-privilege="'oj:contest:registration'"
                        type="primary"
                        @click="openInvite"
                      >
                        邀请用户
                      </AButton>
                      <AButton type="text" @click="loadRegs">
                        <template #icon>
                          <IconParkRefresh />
                        </template>
                      </AButton>
                    </ASpace>
                  </div>
                  <ATable
                    :columns="regColumns"
                    :data-source="regRows"
                    :loading="regLoading"
                    row-key="user_id"
                    size="small"
                    bordered
                    :pagination="false"
                    :scroll="{ x: 640 }"
                  >
                    <template #bodyCell="slotProps">
                      <template v-if="slotProps?.column?.dataIndex === 'username'">
                        <EllipsisText :text="slotProps.record.username" />
                      </template>
                      <template v-else-if="slotProps?.column?.dataIndex === 'nickname'">
                        <EllipsisText :text="slotProps.record.nickname" />
                      </template>
                      <template v-else-if="slotProps?.column?.dataIndex === 'action'">
                        <AButton
                          v-privilege="'oj:contest:registration'"
                          type="link"
                          size="small"
                          danger
                          @click="onUnreg(slotProps.record)"
                        >
                          退赛
                        </AButton>
                      </template>
                    </template>
                  </ATable>
                  <div class="pager">
                    <APagination
                      v-model:current="regPage"
                      v-model:page-size="regSize"
                      :total="regTotal"
                      size="small"
                      show-size-changer
                      :show-total="(t: number) => `共 ${t} 条`"
                      @change="onRegPageChange"
                    />
                  </div>
                </div>
              </ATabPane>

              <ATabPane key="submissions" tab="提交">
                <SubmissionPanel ref="subPanelRef" :contest-id="contestId" />
              </ATabPane>

              <ATabPane key="rank" tab="榜单">
                <div class="panel">
                  <div class="section-head">
                    <div class="section-title" style="margin-bottom: 0">
                      榜单
                      <ATag v-if="rankMeta.mode" style="margin-inline-start: 8px">
                        {{ rankMeta.mode.toUpperCase() }}
                      </ATag>
                      <ATag v-if="rankMeta.frozen === '1'" color="orange">
                        封榜中 {{ rankMeta.freeze_at }}
                      </ATag>
                    </div>
                    <AButton type="text" @click="loadRank">
                      <template #icon>
                        <IconParkRefresh />
                      </template>
                    </AButton>
                  </div>
                  <ATable
                    :columns="rankColumns"
                    :data-source="rankRows"
                    :loading="rankLoading"
                    row-key="user_id"
                    size="small"
                    bordered
                    :pagination="false"
                    :scroll="{ x: 'max-content' }"
                  />
                  <div class="pager">
                    <APagination
                      v-model:current="rankPage"
                      v-model:page-size="rankSize"
                      :total="rankTotal"
                      size="small"
                      show-size-changer
                      :show-total="(t: number) => `共 ${t} 条`"
                      @change="onRankPageChange"
                    />
                  </div>
                </div>
              </ATabPane>
            </ATabs>
          </div>

          <div class="sec-footer">
            <ASpace wrap>
              <AButton
                v-privilege="'oj:contest:update'"
                type="primary"
                :loading="saving"
                @click="saveBasic"
              >
                保存
              </AButton>
              <AButton
                v-if="detail && (detail.status === '0' || detail.phase === 'upcoming')"
                v-privilege="'oj:contest:publish'"
                @click="onPublish"
              >
                发布
              </AButton>
              <AButton
                v-if="detail && detail.status === '1' && detail.phase !== 'ended'"
                v-privilege="'oj:contest:end'"
                danger
                @click="onEnd"
              >
                结束
              </AButton>
              <AButton @click="goBack">返回列表</AButton>
            </ASpace>
          </div>
        </div>
      </ACard>
    </ASpin>

    <AModal
      v-model:open="inviteOpen"
      title="邀请用户报名"
      :confirm-loading="inviteSubmitting"
      ok-text="邀请"
      destroy-on-hidden
      width="720px"
      :styles="{ body: { maxHeight: 'none', overflow: 'hidden' } }"
      @ok="submitInvite"
    >
      <div class="invite-body">
        <div class="invite-search">
          <AInput
            v-model:value="inviteKeyword"
            placeholder="按用户名搜索"
            allow-clear
            style="width: 220px"
            @press-enter="onInviteSearch"
          />
          <AButton type="primary" @click="onInviteSearch">搜索</AButton>
        </div>
        <ATable
          :columns="inviteColumns"
          :data-source="inviteRows"
          :loading="inviteLoading"
          row-key="id"
          size="small"
          bordered
          table-layout="fixed"
          :pagination="false"
          :row-selection="inviteRowSelection"
          :scroll="{ y: 360 }"
        >
          <template #bodyCell="slotProps">
            <template v-if="slotProps?.column?.dataIndex === 'username'">
              <EllipsisText :text="slotProps.record.username" />
            </template>
            <template v-else-if="slotProps?.column?.dataIndex === 'nickname'">
              <EllipsisText :text="slotProps.record.nickname" />
            </template>
            <template v-else-if="slotProps?.column?.dataIndex === 'status'">
              {{ slotProps.record.status === '1' ? '启用' : '停用' }}
            </template>
          </template>
        </ATable>
        <div class="pager">
          <APagination
            v-model:current="invitePage"
            v-model:page-size="inviteSize"
            :total="inviteTotal"
            size="small"
            show-size-changer
            :show-total="(t: number) => `共 ${t} 条`"
            @change="onInvitePageChange"
          />
        </div>
      </div>
    </AModal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  padding-bottom: 10px;
}

.page-spin {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.page :deep(.ant-spin-nested-loading),
.page :deep(.ant-spin-container) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.form-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.form-card :deep(.ant-card-body) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  padding: 16px 20px;
}

.sec-form {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.sec-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
}

.sec-footer {
  flex-shrink: 0;
  padding-top: 12px;
  border-top: 1px solid var(--ant-color-split, #f0f0f0);
}

.page-head {
  margin-bottom: 4px;
}

.page-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.page-title {
  font-size: 16px;
  font-weight: 600;
}

.panel {
  width: 100%;
  padding: 8px 4px 16px;
}

.section-title {
  margin-bottom: 12px;
  font-size: 15px;
  font-weight: 600;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.field-control {
  width: 100%;
  max-width: 420px;
}

.field-wide {
  width: 100%;
  max-width: 860px;
}

.tab-toolbar {
  margin-bottom: 12px;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.invite-body {
  overflow: hidden;
}

.invite-search {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.top-tabs :deep(.ant-tabs-content) {
  min-height: 0;
}
</style>
