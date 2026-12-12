<script setup lang="ts">
/**
 * 门户竞赛详情：主区 Tab（题目/榜单/答疑）+ 右侧公告栏；ACM 赛后可滚榜。
 */
import { message, Modal } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  createContestQuestion,
  getContestDetail,
  getContestRankScroll,
  listContestAnnouncements,
  pageContestQuestion,
  pageContestRank,
  registerContest,
  unregisterContest,
} from '@/api/biz/oj'
import ContestRankBoard from '@/components/biz/oj/contest-rank-board/index.vue'
import ContestScrollboard from '@/components/biz/oj/contest-scrollboard/index.vue'
import { useUserStore } from '@/stores/user'
import { MdViewer } from '@/lib/markdown'

defineOptions({ name: 'PortalContestDetail' })

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const id = computed(() => String(route.params.id || ''))
const loading = ref(false)
const detail = ref<any>(null)
const notFound = ref(false)
const activeTab = ref('problems')
const password = ref('')
const registering = ref(false)
const cancelingRegistration = ref(false)

const rankPage = ref(1)
const rankSize = ref(20)
const rankTotal = ref(0)
const rankRows = ref<any[]>([])
const rankLabels = ref<string[]>([])
const rankMeta = ref({ frozen: '0', freeze_at: '', mode: '' })
const rankLoading = ref(false)
const scrollOpen = ref(false)

const announcements = ref<any[]>([])
const annLoading = ref(false)
const annViewOpen = ref(false)
const annView = ref<{ id?: string; title?: string; content?: string; publish_at?: string }>({})

const questions = ref<any[]>([])
const qaLoading = ref(false)
const qaPage = ref(1)
const qaSize = ref(10)
const qaTotal = ref(0)
const qaMineOnly = ref(false)
const askOpen = ref(false)
const askSaving = ref(false)
const askForm = reactive({ title: '', content: '' })

const phaseText: Record<string, string> = {
  upcoming: '未开始',
  running: '进行中',
  ended: '已结束',
}
const phaseColor: Record<string, string> = {
  upcoming: 'blue',
  running: 'green',
  ended: 'default',
}
const modeText: Record<string, string> = {
  acm: 'ACM',
  oi: 'OI',
  ioi: 'IOI',
  homework: '作业',
}

const needPassword = computed(() => detail.value?.need_password === '1')
const canSelfRegister = computed(
  () =>
    detail.value &&
    detail.value.registered !== '1' &&
    detail.value.phase !== 'ended' &&
    detail.value.visibility !== '1',
)
const canCancelRegistration = computed(
  () => detail.value?.registered === '1' && detail.value?.phase === 'upcoming',
)
const canAsk = computed(
  () =>
    detail.value?.registered === '1' &&
    detail.value?.phase !== 'upcoming' &&
    detail.value?.phase !== 'draft',
)
const canShowRank = computed(() => detail.value?.portal_show_rank !== '0')
const canScrollboard = computed(
  () => canShowRank.value && detail.value?.phase === 'ended' && detail.value?.mode === 'acm',
)

const problemColumns = computed(() => {
  const cols = [
    { title: '题号', dataIndex: 'label', width: 80 },
    { title: '题目', dataIndex: 'title' },
  ]
  if (detail.value?.mode && detail.value.mode !== 'acm') {
    cols.push({ title: '分值', dataIndex: 'score', width: 80 })
  }
  return cols
})

const rankLabelScores = computed(() => {
  const map: Record<string, number> = {}
  for (const p of detail.value?.problems || []) {
    if (p?.label) map[String(p.label)] = Number(p.score) || 100
  }
  return map
})

async function loadAnnouncements() {
  if (!id.value) return
  annLoading.value = true
  try {
    const resp = await listContestAnnouncements(id.value)
    announcements.value = resp.items || []
  } catch {
    announcements.value = []
  } finally {
    annLoading.value = false
  }
}

async function loadQuestions() {
  qaLoading.value = true
  try {
    const resp = await pageContestQuestion({
      contest_id: id.value,
      page: String(qaPage.value),
      page_size: String(qaSize.value),
      mine_only: qaMineOnly.value ? '1' : undefined,
    })
    questions.value = resp.items || []
    qaTotal.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载答疑失败')
  } finally {
    qaLoading.value = false
  }
}

function onQaPageChange(page: number, size: number) {
  qaPage.value = page
  qaSize.value = size
  void loadQuestions()
}

function onQaMineOnlyChange() {
  qaPage.value = 1
  void loadQuestions()
}

async function loadDetail() {
  loading.value = true
  notFound.value = false
  try {
    detail.value = await getContestDetail(id.value)
    void loadAnnouncements()
    if (activeTab.value === 'rank') await loadRank()
    if (activeTab.value === 'qa') await loadQuestions()
  } catch (e: unknown) {
    const err = e as { message?: string; code?: number }
    detail.value = null
    if (err.code === 404) {
      notFound.value = true
    } else {
      message.error(err.message || '加载失败')
    }
  } finally {
    loading.value = false
  }
}

async function onRegister() {
  if (!userStore.isLogin) {
    router.push({ path: '/login', query: { redirect: `/contests/${id.value}` } })
    return
  }
  if (needPassword.value && !password.value.trim()) {
    message.warning('请输入报名密码')
    return
  }
  registering.value = true
  try {
    await registerContest({
      contest_id: id.value,
      password: password.value || undefined,
    })
    message.success('报名成功')
    password.value = ''
    await loadDetail()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '报名失败')
  } finally {
    registering.value = false
  }
}

function confirmCancelRegistration() {
  if (!detail.value || !canCancelRegistration.value) return
  const privateContest = detail.value.visibility === '1'
  Modal.confirm({
    title: '确认取消报名',
    content: privateContest
      ? '取消后你将失去该私有竞赛的访问权限，再次参赛需要管理员重新邀请。'
      : '取消后仍可在开赛前重新报名。',
    okText: '取消报名',
    okType: 'danger',
    cancelText: '保留报名',
    async onOk() {
      cancelingRegistration.value = true
      try {
        await unregisterContest({ contest_id: id.value })
        message.success('已取消报名')
        if (privateContest) {
          await router.push('/contests')
        } else {
          await loadDetail()
        }
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '取消报名失败')
        throw e
      } finally {
        cancelingRegistration.value = false
      }
    },
  })
}

async function loadRank() {
  rankLoading.value = true
  try {
    const resp = await pageContestRank({
      contest_id: id.value,
      page: String(rankPage.value),
      page_size: String(rankSize.value),
    })
    const mode = String(resp.mode || detail.value?.mode || 'acm')
    rankLabels.value = resp.problem_labels || []
    rankRows.value = resp.items || []
    rankTotal.value = Number(resp.total || 0)
    rankMeta.value = {
      frozen: resp.frozen || '0',
      freeze_at: resp.freeze_at || '',
      mode,
    }
  } catch (e: unknown) {
    const err = e as { message?: string; code?: number }
    if (err.code === 403 || err.code === 404) {
      message.warning(err.message || '暂无权限查看榜单')
      return
    }
    message.error(err.message || '加载榜单失败')
  } finally {
    rankLoading.value = false
  }
}

function onTabChange(key: string | number) {
  activeTab.value = String(key)
  if (String(key) === 'rank') void loadRank()
  if (String(key) === 'qa') void loadQuestions()
}

function canOpenProblem(p: any) {
  return detail.value?.registered === '1' && !!p?.problem_id
}

function problemTitleText(p: any) {
  if (canOpenProblem(p)) {
    return `${p.problem_key || ''} ${p.problem_title || ''}`.trim() || p.label
  }
  if (detail.value?.registered !== '1') {
    return `${p.label}（请先报名）`
  }
  return `${p.label}（待开赛）`
}

function openProblem(p: any) {
  if (detail.value?.registered !== '1') {
    message.warning('请先报名竞赛')
    return
  }
  if (!p.problem_id) {
    message.info('竞赛未开始，暂不可查看题面')
    return
  }
  router.push({
    path: `/contests/${id.value}/problems/${p.problem_id}`,
  })
}

function onRankPageChange(page: number, size: number) {
  rankPage.value = page
  rankSize.value = size
  loadRank()
}

function openAnnouncement(item: any) {
  annView.value = {
    id: item.id,
    title: item.title || '',
    content: item.content || '',
    publish_at: item.publish_at || '',
  }
  annViewOpen.value = true
}

function openAsk() {
  if (!userStore.isLogin) {
    router.push({ path: '/login', query: { redirect: `/contests/${id.value}` } })
    return
  }
  if (!canAsk.value) {
    message.warning('开赛后已报名选手可提问')
    return
  }
  askForm.title = ''
  askForm.content = ''
  askOpen.value = true
}

async function submitAsk() {
  if (!askForm.title.trim()) {
    message.warning('请输入标题')
    return
  }
  askSaving.value = true
  try {
    await createContestQuestion({
      contest_id: id.value,
      title: askForm.title,
      content: askForm.content,
    })
    message.success('已提交提问')
    askOpen.value = false
    qaPage.value = 1
    await loadQuestions()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '提问失败')
  } finally {
    askSaving.value = false
  }
}

function loadScrollboardData() {
  return getContestRankScroll(id.value)
}

onMounted(loadDetail)
</script>

<template>
  <div class="oj-page">
    <ASpin :spinning="loading">
      <ACard v-if="notFound" variant="outlined" class="miss-card">
        <div class="miss">
          <h1>竞赛不存在</h1>
          <p class="miss-desc">该竞赛不存在或你无权查看。</p>
          <AButton type="link" @click="router.push('/contests')">返回列表</AButton>
        </div>
      </ACard>

      <div v-else-if="detail" class="layout">
        <ACard class="main" variant="outlined">
          <div class="head">
            <div>
              <h1>{{ detail.title }}</h1>
              <ASpace wrap>
                <ATag>{{ modeText[detail.mode] || detail.mode }}</ATag>
                <ATag :color="phaseColor[detail.phase] || 'default'">
                  {{ phaseText[detail.phase] || detail.phase }}
                </ATag>
                <ATag v-if="detail.visibility === '1'">私有</ATag>
                <span>{{ detail.start_at }} ~ {{ detail.end_at }}</span>
                <span>报名 {{ detail.register_count }}</span>
              </ASpace>
            </div>
            <div class="actions">
              <template v-if="canSelfRegister">
                <AInputPassword
                  v-if="needPassword"
                  v-model:value="password"
                  placeholder="报名密码"
                  style="width: 160px"
                  allow-clear
                  @press-enter="onRegister"
                />
                <AButton type="primary" :loading="registering" @click="onRegister"
                  >报名参赛</AButton
                >
              </template>
              <ASpace v-else-if="detail.registered === '1'" :size="8">
                <ATag color="green">已报名</ATag>
                <AButton
                  v-if="canCancelRegistration"
                  danger
                  :loading="cancelingRegistration"
                  @click="confirmCancelRegistration"
                >
                  取消报名
                </AButton>
              </ASpace>
              <ATag v-else-if="detail.visibility === '1'" color="orange">仅限邀请</ATag>
            </div>
          </div>

          <p v-if="detail.description" class="desc">{{ detail.description }}</p>

          <ATabs v-model:active-key="activeTab" @change="onTabChange">
            <ATabPane key="problems" tab="题目">
              <ATable
                :columns="problemColumns"
                :data-source="detail.problems || []"
                :pagination="false"
                row-key="id"
                size="middle"
              >
                <template #bodyCell="{ column, record }">
                  <template v-if="column.dataIndex === 'title'">
                    <a
                      v-if="canOpenProblem(record)"
                      class="title-link"
                      @click.prevent="openProblem(record)"
                    >
                      {{ problemTitleText(record) }}
                    </a>
                    <span v-else class="title-muted">{{ problemTitleText(record) }}</span>
                  </template>
                </template>
              </ATable>
            </ATabPane>
            <ATabPane v-if="canShowRank" key="rank" tab="榜单">
              <div class="rank-toolbar">
                <ASpace>
                  <ATag v-if="rankMeta.mode">{{ modeText[rankMeta.mode] || rankMeta.mode }}</ATag>
                  <ATag v-if="rankMeta.frozen === '1'" color="orange">
                    封榜中 {{ rankMeta.freeze_at }}
                  </ATag>
                </ASpace>
                <ASpace>
                  <AButton
                    v-if="canScrollboard"
                    type="primary"
                    ghost
                    size="small"
                    @click="scrollOpen = true"
                  >
                    滚榜
                  </AButton>
                  <AButton size="small" @click="loadRank">刷新</AButton>
                </ASpace>
              </div>
              <ContestRankBoard
                :mode="rankMeta.mode || detail.mode || 'acm'"
                :labels="rankLabels"
                :rows="rankRows"
                :loading="rankLoading"
                :start-at="detail.start_at"
                :label-scores="rankLabelScores"
              />
              <div class="pager">
                <APagination
                  v-model:current="rankPage"
                  v-model:page-size="rankSize"
                  :total="rankTotal"
                  show-size-changer
                  :show-total="(t: number) => `共 ${t} 条`"
                  @change="onRankPageChange"
                />
              </div>
            </ATabPane>
            <ATabPane key="qa" tab="答疑">
              <div class="qa-toolbar">
                <ASpace wrap>
                  <ACheckbox v-model:checked="qaMineOnly" @change="onQaMineOnlyChange">
                    只看我的提问
                  </ACheckbox>
                  <span class="qa-hint">默认含公开答疑</span>
                </ASpace>
                <ASpace>
                  <AButton size="small" :loading="qaLoading" @click="loadQuestions">刷新</AButton>
                  <AButton type="primary" size="small" :disabled="!canAsk" @click="openAsk"
                    >我要提问</AButton
                  >
                </ASpace>
              </div>
              <ASpin :spinning="qaLoading">
                <AEmpty v-if="!questions.length" description="暂无答疑" />
                <div v-else class="qa-list">
                  <div v-for="item in questions" :key="item.id" class="qa-item">
                    <div class="qa-item-head">
                      <ASpace wrap>
                        <span class="qa-item-title">{{ item.title }}</span>
                        <ATag v-if="item.mine === '1'" color="blue">我的</ATag>
                        <ATag v-if="item.is_public === '1'">公开</ATag>
                        <ATag :color="item.status === '1' ? 'green' : 'orange'">
                          {{ item.status === '1' ? '已回复' : '待回复' }}
                        </ATag>
                      </ASpace>
                      <div class="qa-item-meta">
                        {{ item.nickname || '选手' }} · {{ item.created_at }}
                      </div>
                    </div>
                    <div class="qa-body">{{ item.content }}</div>
                    <div v-if="item.status === '1'" class="qa-reply">
                      <div class="qa-reply-label">回复</div>
                      <div>{{ item.reply_content }}</div>
                      <div v-if="item.replied_at" class="qa-reply-time">{{ item.replied_at }}</div>
                    </div>
                  </div>
                </div>
                <div class="pager">
                  <APagination
                    v-model:current="qaPage"
                    v-model:page-size="qaSize"
                    :total="qaTotal"
                    show-size-changer
                    :show-total="(t: number) => `共 ${t} 条`"
                    @change="onQaPageChange"
                  />
                </div>
              </ASpin>
            </ATabPane>
          </ATabs>
        </ACard>

        <aside class="side-col">
          <ACard class="side-card" title="竞赛公告" size="small" variant="outlined">
            <ASpin :spinning="annLoading">
              <AEmpty v-if="!announcements.length" description="暂无公告" />
              <div v-else class="ann-list">
                <div
                  v-for="item in announcements"
                  :key="item.id"
                  class="ann-item"
                  @click="openAnnouncement(item)"
                >
                  <div class="ann-title">{{ item.title }}</div>
                  <div class="ann-time">{{ item.publish_at }}</div>
                </div>
              </div>
            </ASpin>
          </ACard>
        </aside>
      </div>
    </ASpin>

    <AModal
      v-model:open="annViewOpen"
      :title="annView.title || '竞赛公告'"
      :footer="null"
      destroy-on-hidden
      width="720px"
      centered
    >
      <div v-if="annView.publish_at" class="ann-view-time">{{ annView.publish_at }}</div>
      <MdViewer :value="annView.content || ''" editor-id="contest-ann-view" />
    </AModal>

    <AModal
      v-model:open="askOpen"
      title="提出问题"
      :confirm-loading="askSaving"
      ok-text="提交"
      destroy-on-hidden
      @ok="submitAsk"
    >
      <AForm layout="vertical">
        <AFormItem label="标题" required>
          <AInput
            v-model:value="askForm.title"
            :maxlength="200"
            show-count
            allow-clear
            placeholder="请输入标题"
          />
        </AFormItem>
        <AFormItem label="内容">
          <ATextarea
            v-model:value="askForm.content"
            :rows="6"
            allow-clear
            placeholder="请输入内容"
          />
        </AFormItem>
      </AForm>
    </AModal>

    <ContestScrollboard
      v-model:open="scrollOpen"
      :load-data="loadScrollboardData"
      :start-at="detail?.start_at || ''"
    />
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
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 16px;
  align-items: start;
}
.main {
  min-width: 0;
}
.side-col {
  min-width: 0;
}
.side-card {
  position: sticky;
  top: 16px;
}
.miss-card {
  max-width: 520px;
  margin: 48px auto;
}
.miss {
  text-align: center;
  padding: 24px 8px;
}
.miss h1 {
  margin: 0 0 12px;
  font-size: 22px;
}
.miss-desc {
  margin: 0 0 16px;
  color: rgba(0, 0, 0, 0.65);
}
.head {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: flex-start;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
.head h1 {
  margin: 0 0 8px;
  font-size: 24px;
}
.actions {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.desc {
  white-space: pre-wrap;
  margin: 0 0 16px;
  color: rgba(0, 0, 0, 0.75);
}
.title-link {
  color: inherit;
  font-weight: 500;
}
.title-muted {
  color: rgba(0, 0, 0, 0.45);
}
.title-link:hover {
  color: #1677ff;
}
.rank-toolbar,
.qa-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  gap: 8px;
}
.qa-hint {
  color: rgba(0, 0, 0, 0.45);
  font-size: 13px;
}
.qa-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.qa-item {
  padding: 12px 0;
  border-bottom: 1px solid rgba(0, 0, 0, 0.06);
}
.qa-item:last-child {
  border-bottom: none;
}
.qa-item-title {
  font-weight: 600;
}
.qa-item-meta {
  margin-top: 4px;
  color: rgba(0, 0, 0, 0.45);
  font-size: 12px;
}
.qa-body {
  white-space: pre-wrap;
  margin: 8px 0;
}
.qa-reply {
  padding: 10px 12px;
  background: rgba(0, 0, 0, 0.02);
  border-radius: 6px;
  white-space: pre-wrap;
}
.qa-reply-label {
  font-weight: 600;
  margin-bottom: 4px;
}
.qa-reply-time {
  margin-top: 6px;
  color: rgba(0, 0, 0, 0.45);
  font-size: 12px;
}
.ann-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.ann-item {
  cursor: pointer;
  padding: 8px 0;
  border-bottom: 1px solid rgba(0, 0, 0, 0.06);
}
.ann-item:last-child {
  border-bottom: none;
}
.ann-title {
  font-weight: 500;
}
.ann-time,
.ann-view-time {
  margin-top: 4px;
  color: rgba(0, 0, 0, 0.45);
  font-size: 12px;
}
.ann-view-time {
  margin: 0 0 12px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
@media (max-width: 767px) {
  .layout {
    grid-template-columns: 1fr;
  }
  .side-col {
    order: 2;
  }
  .main {
    order: 1;
  }
  .side-card {
    position: static;
  }
}
</style>
