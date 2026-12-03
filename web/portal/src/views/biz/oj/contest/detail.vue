<script setup lang="ts">
/**
 * 门户竞赛详情：公开赛直接展示；密码仅挡报名；私有未报名由接口 404。
 */
import { message } from 'antdv-next'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getContestDetail, pageContestRank, registerContest } from '@/api/biz/oj'
import { useUserStore } from '@/stores/user'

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

const rankPage = ref(1)
const rankSize = ref(20)
const rankTotal = ref(0)
const rankRows = ref<any[]>([])
const rankLabels = ref<string[]>([])
const rankMeta = ref({ frozen: '0', freeze_at: '', mode: '' })
const rankLoading = ref(false)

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

const needPassword = computed(() => detail.value?.need_password === '1')
const canSelfRegister = computed(
  () =>
    detail.value &&
    detail.value.registered !== '1' &&
    detail.value.phase !== 'ended' &&
    detail.value.visibility !== '1',
)

const problemColumns = [
  { title: '题号', dataIndex: 'label', width: 80 },
  { title: '题目', dataIndex: 'title' },
  { title: '分值', dataIndex: 'score', width: 80 },
]

const rankBaseColumns = [
  { title: '#', dataIndex: 'rank', width: 60 },
  { title: '选手', dataIndex: 'nickname', width: 140 },
  { title: '通过', dataIndex: 'solved', width: 70 },
  { title: '罚时', dataIndex: 'penalty', width: 90 },
  { title: '总分', dataIndex: 'score', width: 80 },
]

const rankColumns = computed(() => [
  ...rankBaseColumns,
  ...rankLabels.value.map((lb) => ({ title: lb, dataIndex: `cell_${lb}`, width: 90 })),
])

async function loadDetail() {
  loading.value = true
  notFound.value = false
  try {
    detail.value = await getContestDetail(id.value)
    if (activeTab.value === 'rank') {
      await loadRank()
    }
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

async function loadRank() {
  rankLoading.value = true
  try {
    const resp = await pageContestRank({
      contest_id: id.value,
      page: String(rankPage.value),
      page_size: String(rankSize.value),
    })
    rankLabels.value = resp.problem_labels || []
    rankRows.value = (resp.items || []).map((row: any) => {
      const mapped: any = { ...row }
      for (const cell of row.cells || []) {
        const scorePart = Number(cell.score) > 0 ? `/${cell.score}` : ''
        mapped[`cell_${cell.label}`] = `${cell.verdict || '-'}${scorePart}`
      }
      return mapped
    })
    rankTotal.value = Number(resp.total || 0)
    rankMeta.value = {
      frozen: resp.frozen || '0',
      freeze_at: resp.freeze_at || '',
      mode: resp.mode || '',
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
  // 1. 未报名不可进工作台；无 problem_id 表示未开赛/未授权
  if (detail.value?.registered !== '1') {
    message.warning('请先报名竞赛')
    return
  }
  if (!p.problem_id) {
    message.info('竞赛未开始，暂不可查看题面')
    return
  }
  // 2. 跳转竞赛专用工作台（不走练习题面）
  router.push({
    path: `/contests/${id.value}/problems/${p.problem_id}`,
  })
}

function onRankPageChange(page: number, size: number) {
  rankPage.value = page
  rankSize.value = size
  loadRank()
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

      <ACard v-else-if="detail" variant="outlined">
        <div class="head">
          <div>
            <h1>{{ detail.title }}</h1>
            <ASpace wrap>
              <ATag>{{ detail.mode?.toUpperCase() }}</ATag>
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
              <AButton type="primary" :loading="registering" @click="onRegister">报名参赛</AButton>
            </template>
            <ATag v-else-if="detail.registered === '1'" color="green">已报名</ATag>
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
          <ATabPane key="rank" tab="榜单">
            <div class="rank-toolbar">
              <ASpace>
                <ATag v-if="rankMeta.mode">{{ rankMeta.mode.toUpperCase() }}</ATag>
                <ATag v-if="rankMeta.frozen === '1'" color="orange">
                  封榜中 {{ rankMeta.freeze_at }}
                </ATag>
              </ASpace>
              <AButton size="small" @click="loadRank">刷新</AButton>
            </div>
            <ATable
              :columns="rankColumns"
              :data-source="rankRows"
              :loading="rankLoading"
              row-key="user_id"
              size="small"
              :pagination="false"
              :scroll="{ x: 720 }"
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
        </ATabs>
      </ACard>
    </ASpin>
  </div>
</template>

<style scoped>
.oj-page {
  width: 100%;
  box-sizing: border-box;
  padding: 24px 20px 48px;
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
.rank-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  gap: 8px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
