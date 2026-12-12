<script setup lang="ts">
/**
 * 竞赛编辑整页：布局对齐题目编辑（Card + Tabs + 底栏）。
 */
import { message, Modal } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  bindContestProblems,
  createContestAnnouncement,
  deleteContestAnnouncement,
  endContest,
  forceUnregister,
  getContestDetail,
  getContestRankScroll,
  inviteContestUsers,
  pageContestAnnouncement,
  pageContestQuestion,
  pageContestRank,
  pageContestRegistration,
  publishContest,
  publishContestAnnouncement,
  replyContestQuestion,
  updateContest,
  updateContestAnnouncement,
} from '@/api/biz/oj-contest'
import { pageBizUser } from '@/api/biz/user'
import ContestRankBoard from '@/components/biz/oj/contest-rank-board/index.vue'
import ContestScrollboard from '@/components/biz/oj/contest-scrollboard/index.vue'
import ContestSimilarity from '@/components/biz/oj/contest-similarity/index.vue'
import ProblemPicker, {
  type ProblemPickerValue,
} from '@/components/biz/oj/problem-picker/index.vue'
import SubmissionPanel from '@/components/biz/oj/submission-panel/index.vue'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import { withEllipsisColumns } from '@/lib/ui/table'
import { MdEditor } from '@/lib/markdown'

const DATETIME_FMT = 'YYYY-MM-DD HH:mm:ss'

defineOptions({ name: 'OjContestEdit' })

const route = useRoute()
const router = useRouter()
const contestId = computed(() => String(route.query.id || ''))
const pageTitle = computed(() =>
  detail.value?.title ? `编辑竞赛 · ${detail.value.title}` : '编辑竞赛',
)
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
  { label: 'IOI', value: 'ioi' },
  { label: '作业', value: 'homework' },
]
const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', ioi: 'IOI', homework: '作业' }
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
  portal_show_rank: '1',
  portal_show_submission: '1',
})

function setPortalShowRank(value: unknown) {
  form.portal_show_rank = value ? '1' : '0'
}

function setPortalShowSubmission(value: unknown) {
  form.portal_show_submission = value ? '1' : '0'
}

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
  return problems.value.filter((p) => p !== row && p.problem_id).map((p) => String(p.problem_id))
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
      portal_show_rank: d.portal_show_rank ?? '1',
      portal_show_submission: d.portal_show_submission ?? '1',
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
    const err = e as { message?: string; code?: number }
    message.error(err.message || '加载竞赛失败')
    // 竞赛已删除或不存在时退出编辑页，避免刷新后空壳页反复报错
    if (err.code === 404 || err.message === '竞赛不存在') {
      router.replace('/oj/contest')
    }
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
const scrollOpen = ref(false)
const canScrollboard = computed(
  () => detail.value?.phase === 'ended' && (form.mode || detail.value?.mode) === 'acm',
)

function loadScrollboardData() {
  return getContestRankScroll(contestId.value)
}

/** 新标签打开榜单投屏页 */
function openRankFullscreen() {
  if (!contestId.value) return
  const href = router.resolve({
    path: '/oj/contest/rank-board',
    query: { id: contestId.value },
  }).href
  window.open(href, '_blank')
}

/** 新标签打开滚榜投屏页 */
function openScrollFullscreen() {
  if (!contestId.value || !canScrollboard.value) return
  const href = router.resolve({
    path: '/oj/contest/scroll-board',
    query: { id: contestId.value },
  }).href
  window.open(href, '_blank')
}

const annPage = ref(1)
const annSize = ref(10)
const annTotal = ref(0)
const annRows = ref<any[]>([])
const annLoading = ref(false)
const annModalOpen = ref(false)
const annSaving = ref(false)
const annForm = reactive({ id: '', title: '', content: '' })

const qaPage = ref(1)
const qaSize = ref(20)
const qaTotal = ref(0)
const qaRows = ref<any[]>([])
const qaLoading = ref(false)
const replyOpen = ref(false)
const replySaving = ref(false)
const replyForm = reactive({ id: '', title: '', content: '', reply_content: '', is_public: false })

/** 分制赛题号满分，供榜单区分满分/部分分底色 */
const rankLabelScores = computed(() => {
  const map: Record<string, number> = {}
  for (const p of problems.value || []) {
    if (p?.label) map[String(p.label)] = Number(p.score) || 100
  }
  return map
})

async function loadRank() {
  rankLoading.value = true
  try {
    const resp = await pageContestRank({
      contest_id: contestId.value,
      page: String(rankPage.value),
      page_size: String(rankSize.value),
    })
    const mode = String(resp.mode || form.mode || 'acm')
    rankLabels.value = resp.problem_labels || []
    rankRows.value = resp.items || []
    rankTotal.value = Number(resp.total || 0)
    rankMeta.value = {
      mode,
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

async function loadAnnouncements() {
  annLoading.value = true
  try {
    const resp = await pageContestAnnouncement({
      contest_id: contestId.value,
      page: String(annPage.value),
      page_size: String(annSize.value),
    })
    annRows.value = resp.items || []
    annTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载公告失败')
  } finally {
    annLoading.value = false
  }
}

function openAnnCreate() {
  Object.assign(annForm, { id: '', title: '', content: '' })
  annModalOpen.value = true
}

function openAnnEdit(row: any) {
  Object.assign(annForm, {
    id: row.id,
    title: row.title || '',
    content: row.content || '',
  })
  annModalOpen.value = true
}

async function saveAnnouncement() {
  if (!annForm.title.trim()) {
    message.warning('请输入标题')
    return
  }
  annSaving.value = true
  try {
    if (annForm.id) {
      await updateContestAnnouncement({
        id: annForm.id,
        title: annForm.title,
        content: annForm.content,
      })
    } else {
      await createContestAnnouncement({
        contest_id: contestId.value,
        title: annForm.title,
        content: annForm.content,
      })
    }
    message.success('已保存')
    annModalOpen.value = false
    await loadAnnouncements()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    annSaving.value = false
  }
}

function onPublishAnnouncement(row: any) {
  Modal.confirm({
    title: '发布公告',
    content: `确认发布「${row.title}」？`,
    onOk: async () => {
      await publishContestAnnouncement(row.id)
      message.success('已发布')
      await loadAnnouncements()
    },
  })
}

function onDeleteAnnouncement(row: any) {
  Modal.confirm({
    title: '删除公告',
    content: `确认删除「${row.title}」？`,
    onOk: async () => {
      await deleteContestAnnouncement(row.id)
      message.success('已删除')
      await loadAnnouncements()
    },
  })
}

function onAnnPageChange(page: number, size: number) {
  annPage.value = page
  annSize.value = size
  loadAnnouncements()
}

function onQaPageChange(page: number, size: number) {
  qaPage.value = page
  qaSize.value = size
  loadQuestions()
}

async function loadQuestions() {
  qaLoading.value = true
  try {
    const resp = await pageContestQuestion({
      contest_id: contestId.value,
      page: String(qaPage.value),
      page_size: String(qaSize.value),
    })
    qaRows.value = resp.items || []
    qaTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载提问失败')
  } finally {
    qaLoading.value = false
  }
}

function openReply(row: any) {
  Object.assign(replyForm, {
    id: row.id,
    title: row.title || '',
    content: row.content || '',
    reply_content: row.reply_content || '',
    is_public: row.is_public === '1',
  })
  replyOpen.value = true
}

async function submitReply() {
  if (!replyForm.reply_content.trim()) {
    message.warning('请输入回复内容')
    return
  }
  replySaving.value = true
  try {
    await replyContestQuestion({
      id: replyForm.id,
      reply_content: replyForm.reply_content,
      is_public: replyForm.is_public ? '1' : '0',
    })
    message.success('已回复')
    replyOpen.value = false
    await loadQuestions()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '回复失败')
  } finally {
    replySaving.value = false
  }
}

const subPanelRef = ref<InstanceType<typeof SubmissionPanel> | null>(null)
const simPanelRef = ref<InstanceType<typeof ContestSimilarity> | null>(null)

function onTabChange(key: string | number) {
  const k = String(key)
  activeTab.value = k
  if (k === 'reg') loadRegs()
  if (k === 'rank') loadRank()
  if (k === 'submissions') subPanelRef.value?.reload()
  if (k === 'similarity') simPanelRef.value?.reload()
  if (k === 'announcement') loadAnnouncements()
  if (k === 'question') loadQuestions()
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
              <AButton @click="goBack">返回列表</AButton>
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
                      <ACol :xs="24" :sm="16" :lg="16">
                        <AFormItem
                          label="标题"
                          name="title"
                          :rules="[{ required: true, message: '请输入标题' }]"
                        >
                          <AInput
                            v-model:value="form.title"
                            class="field-control"
                            placeholder="请输入竞赛标题"
                            :maxlength="128"
                            show-count
                            allow-clear
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="8" :lg="8">
                        <AFormItem label="模式" name="mode">
                          <ASelect
                            v-model:value="form.mode"
                            class="field-control"
                            placeholder="请选择赛制"
                            :options="modeOptions"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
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
                            placeholder="请选择开始时间"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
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
                            placeholder="请选择结束时间"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
                        <AFormItem label="可见性" name="visibility">
                          <ASelect
                            v-model:value="form.visibility"
                            class="field-control"
                            placeholder="请选择可见性"
                            :options="visibilityOptions"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
                        <AFormItem label="报名方式" name="register_type">
                          <ASelect
                            v-model:value="form.register_type"
                            class="field-control"
                            placeholder="请选择报名方式"
                            :options="registerOptions"
                            :disabled="form.visibility === '1'"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol
                        v-if="form.visibility !== '1' && form.register_type === '1'"
                        :xs="24"
                        :sm="12"
                        :lg="8"
                      >
                        <AFormItem label="报名密码" name="register_password">
                          <AInput
                            v-model:value="form.register_password"
                            class="field-control"
                            placeholder="请输入报名密码"
                            allow-clear
                          />
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
                        <AFormItem label="封榜分钟" name="freeze_minutes">
                          <AInput
                            v-model:value="form.freeze_minutes"
                            class="field-control"
                            placeholder="0 表示不封榜"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol v-if="form.mode === 'acm'" :xs="24" :sm="12" :lg="8">
                        <AFormItem label="ACM 罚时分钟" name="penalty_minutes">
                          <AInput
                            v-model:value="form.penalty_minutes"
                            class="field-control"
                            placeholder="每次非 CE 罚时分钟"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol v-else-if="form.mode === 'homework'" :xs="24" :sm="12" :lg="8">
                        <AFormItem label="作业计分" name="oi_score_policy">
                          <ASelect
                            v-model:value="form.oi_score_policy"
                            class="field-control"
                            placeholder="请选择计分策略"
                            :options="oiPolicyOptions"
                          />
                        </AFormItem>
                      </ACol>
                      <ACol v-else-if="form.mode === 'oi'" :xs="24" :sm="12" :lg="8">
                        <AFormItem label="计分规则">
                          <span class="mode-hint">OI：按末次提交计分</span>
                        </AFormItem>
                      </ACol>
                      <ACol v-else-if="form.mode === 'ioi'" :xs="24" :sm="12" :lg="8">
                        <AFormItem label="计分规则">
                          <span class="mode-hint">IOI：按最高分计分</span>
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
                        <AFormItem label="门户可看榜单" name="portal_show_rank">
                          <ASwitch
                            :checked="form.portal_show_rank === '1'"
                            checked-children="开"
                            un-checked-children="关"
                            @update:checked="setPortalShowRank"
                          />
                          <span class="mode-hint" style="margin-inline-start: 8px"
                            >关闭后门户选手不可看榜单</span
                          >
                        </AFormItem>
                      </ACol>
                      <ACol :xs="24" :sm="12" :lg="8">
                        <AFormItem label="门户可看提交" name="portal_show_submission">
                          <ASwitch
                            :checked="form.portal_show_submission === '1'"
                            checked-children="开"
                            un-checked-children="关"
                            @update:checked="setPortalShowSubmission"
                          />
                          <span class="mode-hint" style="margin-inline-start: 8px"
                            >关闭后不可看他人竞赛提交</span
                          >
                        </AFormItem>
                      </ACol>
                      <ACol :span="24">
                        <AFormItem label="简介" name="description">
                          <ATextarea
                            v-model:value="form.description"
                            placeholder="请输入竞赛简介 / 规则说明"
                            :rows="4"
                            class="field-wide"
                            allow-clear
                          />
                        </AFormItem>
                      </ACol>
                    </ARow>
                  </AForm>
                  <div class="tab-actions">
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
                    </ASpace>
                  </div>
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
                        <AInput
                          v-model:value="slotProps.record.label"
                          style="width: 72px"
                          placeholder="请输入标签"
                        />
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
                        <AInput
                          v-model:value="slotProps.record.score"
                          style="width: 80px"
                          placeholder="请输入分值"
                        />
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

              <ATabPane key="similarity" tab="相似检测">
                <div class="panel">
                  <ContestSimilarity
                    ref="simPanelRef"
                    :contest-id="contestId"
                    :problems="problems"
                  />
                </div>
              </ATabPane>

              <ATabPane key="rank" tab="榜单">
                <div class="panel">
                  <div class="section-head">
                    <div class="section-title" style="margin-bottom: 0">
                      榜单
                      <ATag v-if="rankMeta.mode" style="margin-inline-start: 8px">
                        {{ modeText[rankMeta.mode] || rankMeta.mode }}
                      </ATag>
                      <ATag v-if="rankMeta.frozen === '1'" color="orange">
                        封榜中 {{ rankMeta.freeze_at }}
                      </ATag>
                    </div>
                    <ASpace>
                      <AButton
                        v-if="canScrollboard"
                        type="primary"
                        ghost
                        @click="scrollOpen = true"
                      >
                        滚榜
                      </AButton>
                      <AButton v-if="canScrollboard" @click="openScrollFullscreen">
                        滚榜全屏
                      </AButton>
                      <AButton @click="openRankFullscreen">榜单全屏</AButton>
                      <AButton type="text" @click="loadRank">
                        <template #icon>
                          <IconParkRefresh />
                        </template>
                      </AButton>
                    </ASpace>
                  </div>
                  <ContestRankBoard
                    :mode="rankMeta.mode || form.mode || 'acm'"
                    :labels="rankLabels"
                    :rows="rankRows"
                    :loading="rankLoading"
                    :start-at="form.start_at || detail?.start_at"
                    :label-scores="rankLabelScores"
                    scroll-x="max-content"
                    bordered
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

              <ATabPane key="announcement" tab="公告">
                <div class="panel">
                  <div class="section-head">
                    <div class="section-title" style="margin-bottom: 0">竞赛公告</div>
                    <AButton type="primary" @click="openAnnCreate">新建公告</AButton>
                  </div>
                  <ATable
                    :loading="annLoading"
                    :data-source="annRows"
                    :pagination="false"
                    row-key="id"
                    size="small"
                    :columns="[
                      { title: '标题', dataIndex: 'title' },
                      { title: '状态', dataIndex: 'status', width: 90 },
                      { title: '发布时间', dataIndex: 'publish_at', width: 180 },
                      { title: '操作', dataIndex: 'action', width: 220 },
                    ]"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.dataIndex === 'status'">
                        <ATag :color="record.status === '1' ? 'green' : 'default'">
                          {{ record.status === '1' ? '已发布' : '草稿' }}
                        </ATag>
                      </template>
                      <template v-else-if="column.dataIndex === 'action'">
                        <ASpace>
                          <AButton type="link" size="small" @click="openAnnEdit(record)"
                            >编辑</AButton
                          >
                          <AButton
                            v-if="record.status !== '1'"
                            type="link"
                            size="small"
                            @click="onPublishAnnouncement(record)"
                          >
                            发布
                          </AButton>
                          <AButton
                            type="link"
                            size="small"
                            danger
                            @click="onDeleteAnnouncement(record)"
                          >
                            删除
                          </AButton>
                        </ASpace>
                      </template>
                    </template>
                  </ATable>
                  <div class="pager">
                    <APagination
                      v-model:current="annPage"
                      v-model:page-size="annSize"
                      :total="annTotal"
                      size="small"
                      show-size-changer
                      :show-total="(t: number) => `共 ${t} 条`"
                      @change="onAnnPageChange"
                    />
                  </div>
                </div>
              </ATabPane>

              <ATabPane key="question" tab="答疑">
                <div class="panel">
                  <div class="section-head">
                    <div class="section-title" style="margin-bottom: 0">提问答疑</div>
                    <AButton type="text" @click="loadQuestions">
                      <template #icon>
                        <IconParkRefresh />
                      </template>
                    </AButton>
                  </div>
                  <ATable
                    :loading="qaLoading"
                    :data-source="qaRows"
                    :pagination="false"
                    row-key="id"
                    size="small"
                    :columns="[
                      { title: '选手', dataIndex: 'nickname', width: 120 },
                      { title: '标题', dataIndex: 'title' },
                      { title: '状态', dataIndex: 'status', width: 90 },
                      { title: '公开', dataIndex: 'is_public', width: 80 },
                      { title: '提问时间', dataIndex: 'created_at', width: 180 },
                      { title: '操作', dataIndex: 'action', width: 100 },
                    ]"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.dataIndex === 'nickname'">
                        {{ record.nickname || record.username || record.user_id }}
                      </template>
                      <template v-else-if="column.dataIndex === 'status'">
                        <ATag :color="record.status === '1' ? 'green' : 'orange'">
                          {{ record.status === '1' ? '已回复' : '待回复' }}
                        </ATag>
                      </template>
                      <template v-else-if="column.dataIndex === 'is_public'">
                        {{ record.is_public === '1' ? '是' : '否' }}
                      </template>
                      <template v-else-if="column.dataIndex === 'action'">
                        <AButton type="link" size="small" @click="openReply(record)">回复</AButton>
                      </template>
                    </template>
                  </ATable>
                  <div class="pager">
                    <APagination
                      v-model:current="qaPage"
                      v-model:page-size="qaSize"
                      :total="qaTotal"
                      size="small"
                      show-size-changer
                      :show-total="(t: number) => `共 ${t} 条`"
                      @change="onQaPageChange"
                    />
                  </div>
                </div>
              </ATabPane>
            </ATabs>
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

    <AModal
      v-model:open="annModalOpen"
      :title="annForm.id ? '编辑公告' : '新建公告'"
      :confirm-loading="annSaving"
      ok-text="保存"
      destroy-on-hidden
      width="880px"
      @ok="saveAnnouncement"
    >
      <AForm layout="vertical">
        <AFormItem label="标题" required>
          <AInput
            v-model:value="annForm.title"
            placeholder="请输入公告标题"
            :maxlength="200"
            show-count
            allow-clear
          />
        </AFormItem>
        <AFormItem label="正文（Markdown）">
          <MdEditor v-model="annForm.content" editor-id="contest-ann-md" height="360px" />
        </AFormItem>
      </AForm>
    </AModal>

    <AModal
      v-model:open="replyOpen"
      title="回复提问"
      :confirm-loading="replySaving"
      ok-text="提交回复"
      destroy-on-hidden
      width="640px"
      @ok="submitReply"
    >
      <div class="reply-meta">
        <div>
          <strong>{{ replyForm.title }}</strong>
        </div>
        <pre class="reply-q">{{ replyForm.content }}</pre>
      </div>
      <AForm layout="vertical">
        <AFormItem label="回复内容" required>
          <ATextarea
            v-model:value="replyForm.reply_content"
            placeholder="请输入回复内容"
            :rows="6"
            allow-clear
          />
        </AFormItem>
        <AFormItem label="公开答疑">
          <ASwitch v-model:checked="replyForm.is_public" />
          <span style="margin-inline-start: 8px; color: rgba(0, 0, 0, 0.45)"
            >勾选后全体参赛可见</span
          >
        </AFormItem>
      </AForm>
    </AModal>

    <ContestScrollboard
      v-model:open="scrollOpen"
      :load-data="loadScrollboardData"
      :start-at="form.start_at || detail?.start_at || ''"
    />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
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
  min-width: 0;
  /* 禁止横向滚动：ARow gutter 负边距等易撑出 1px 水平条 */
  overflow-x: hidden;
  overflow-y: auto;
}

.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 4px;
  min-width: 0;
}

.tab-actions {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--ant-color-split, #f0f0f0);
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
  max-width: 100%;
  min-width: 0;
  box-sizing: border-box;
  padding: 8px 4px 16px;
}

.panel :deep(.ant-row) {
  max-width: 100%;
}

.panel :deep(.ant-form-item) {
  max-width: 100%;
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
}

.mode-hint {
  color: rgba(0, 0, 0, 0.45);
  line-height: 32px;
}

.field-wide {
  width: 100%;
  box-sizing: border-box;
}

.field-wide :deep(textarea) {
  max-width: 100%;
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

.top-tabs {
  min-width: 0;
}

.top-tabs :deep(.ant-tabs-content),
.top-tabs :deep(.ant-tabs-content-holder),
.top-tabs :deep(.ant-tabs-tabpane) {
  min-width: 0;
  min-height: 0;
  overflow-x: hidden;
}

.reply-meta {
  margin-bottom: 12px;
}

.reply-q {
  margin: 8px 0 0;
  padding: 8px 12px;
  white-space: pre-wrap;
  background: rgba(0, 0, 0, 0.02);
  border-radius: 6px;
  max-height: 160px;
  overflow: auto;
}
</style>
