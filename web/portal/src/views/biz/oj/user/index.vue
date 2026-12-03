<script setup lang="ts">
/**
 * 公开用户主页：资料卡；右侧贡献热力图 + Tab（近期竞赛 / 通过题目 / 最近提交）。
 */
import { normalizeVerdict, verdictColor, verdictLabel } from '@light/shared/oj/verdict'
import { message } from 'antdv-next'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getUserRecentContests, pageSubmission } from '@/api/biz/oj'
import { getUserPublic, publicAvatarUrl } from '@/api/user'
import ContributionHeatmap from '@/components/biz/oj/contribution-heatmap/index.vue'

defineOptions({ name: 'PortalUserHome' })

/** 最近提交仅预览少量行；禁止用大 page_size 当全量列表 */
const RECENT_LIMIT = 5

const route = useRoute()
const router = useRouter()

const userId = computed(() => String(route.params.id || '').trim())

const loading = ref(false)
const profile = ref<any>(null)
const total = ref(0)
const recentItems = ref<any[]>([])
const tableLoading = ref(false)
const contestLoading = ref(false)
const recentContests = ref<any[]>([])
/** 右侧内容 Tab：竞赛 / 通过题 / 提交 */
const activeTab = ref<'contests' | 'solved' | 'submissions'>('contests')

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
const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', ioi: 'IOI', homework: '作业' }

const avatarSrc = computed(() => {
  if (!profile.value?.id) return ''
  return publicAvatarUrl(String(profile.value.id), profile.value.avatar || undefined)
})

const displayName = computed(() => profile.value?.nickname || '用户')
const initial = computed(() => (displayName.value || '?').slice(0, 1).toUpperCase())

const acceptCount = computed(() => Number(profile.value?.accept_count || 0))
const submitCount = computed(() => Number(profile.value?.submit_count || 0))
const acceptRate = computed(() => {
  if (!submitCount.value) return '0%'
  return `${Math.round((acceptCount.value * 100) / submitCount.value)}%`
})

const joinedDate = computed(() => {
  const raw = String(profile.value?.created_at || '')
  return raw ? raw.slice(0, 10) : '-'
})

/** 通过题预览来自公开主页接口的固定上限字段，不再前端用提交分页拼 */
const solvedPins = computed<any[]>(() => {
  const items = profile.value?.accepted_items
  return Array.isArray(items) ? items : []
})

const solvedColumns = [
  { title: '题号', dataIndex: 'problem_key', width: 100 },
  { title: '标题', dataIndex: 'problem_title' },
  { title: '语言', dataIndex: 'language', width: 80 },
]

const recentColumns = [
  { title: '结果', dataIndex: 'verdict', width: 120 },
  { title: '题号', dataIndex: 'problem_key', width: 100 },
  { title: '标题', dataIndex: 'problem_title' },
  { title: '语言', dataIndex: 'language', width: 80 },
  { title: '提交时间', dataIndex: 'created_at', width: 180 },
]

async function loadProfile() {
  if (!userId.value) return
  loading.value = true
  try {
    profile.value = await getUserPublic(userId.value)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '用户不存在')
    profile.value = null
  } finally {
    loading.value = false
  }
}

async function loadSubmissions() {
  if (!profile.value?.id) {
    recentItems.value = []
    total.value = 0
    return
  }
  tableLoading.value = true
  try {
    const resp = await pageSubmission({
      page: '1',
      page_size: String(RECENT_LIMIT),
      user_id: String(profile.value.id),
    })
    recentItems.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载提交失败')
  } finally {
    tableLoading.value = false
  }
}

async function loadContests() {
  if (!profile.value?.id) {
    recentContests.value = []
    return
  }
  contestLoading.value = true
  try {
    const resp = await getUserRecentContests({
      user_id: String(profile.value.id),
      limit: '5',
    })
    recentContests.value = resp.items || []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载近期竞赛失败')
  } finally {
    contestLoading.value = false
  }
}

async function reload() {
  activeTab.value = 'contests'
  await loadProfile()
  await Promise.all([loadSubmissions(), loadContests()])
}

function openSubmission(record: any) {
  router.push(`/status/${record.id}`)
}

function openProblem(record: any) {
  if (!record?.problem_id) return
  router.push(`/problems/${record.problem_id}`)
}

function openContest(record: any) {
  if (!record?.id) return
  router.push(`/contests/${record.id}`)
}

watch(
  () => route.params.id,
  () => {
    void reload()
  },
)

onMounted(() => {
  void reload()
})
</script>

<template>
  <div class="oj-page">
    <ASpin :spinning="loading">
      <template v-if="profile">
        <AFlex :gap="16" align="flex-start" wrap="wrap">
          <!-- 左侧：资料卡 -->
          <AFlex vertical :gap="16" class="left-col">
            <ACard variant="outlined">
              <AFlex vertical :gap="12" align="center">
                <AAvatar :size="120" :src="avatarSrc || undefined" style="background: #1677ff">
                  {{ initial }}
                </AAvatar>
                <ATypographyTitle :level="3" style="margin: 0; text-align: center">
                  {{ displayName }}
                </ATypographyTitle>
                <ATypographyText type="secondary">在 ACOJ 上刷题训练中</ATypographyText>
                <ATypographyText type="secondary">{{ joinedDate }} 加入</ATypographyText>
              </AFlex>

              <AFlex justify="space-around" style="margin-top: 20px">
                <AFlex vertical align="center" :gap="2">
                  <ATypographyText strong>{{ acceptCount }}</ATypographyText>
                  <ATypographyText type="secondary">通过</ATypographyText>
                </AFlex>
                <AFlex vertical align="center" :gap="2">
                  <ATypographyText strong>{{ submitCount }}</ATypographyText>
                  <ATypographyText type="secondary">提交</ATypographyText>
                </AFlex>
                <AFlex vertical align="center" :gap="2">
                  <ATypographyText strong>{{ acceptRate }}</ATypographyText>
                  <ATypographyText type="secondary">通过率</ATypographyText>
                </AFlex>
              </AFlex>

              <AButton block style="margin-top: 16px" @click="router.push('/problems')">
                去题库看看
              </AButton>
            </ACard>
          </AFlex>

          <!-- 右侧 Overview：贡献 + Tab 切换内容 -->
          <AFlex vertical :gap="16" style="flex: 1; min-width: 280px">
            <ACard title="贡献" variant="outlined">
              <ContributionHeatmap v-if="profile?.id" :user-id="String(profile.id)" />
            </ACard>

            <ACard variant="outlined" class="overview-tabs-card">
              <ATabs v-model:active-key="activeTab">
                <ATabPane key="contests" tab="近期竞赛">
                  <ASpin :spinning="contestLoading">
                    <AEmpty v-if="!recentContests.length" description="暂无可见竞赛" />
                    <div v-else class="contest-list">
                      <button
                        v-for="it in recentContests"
                        :key="it.id"
                        type="button"
                        class="contest-item"
                        @click="openContest(it)"
                      >
                        <div class="contest-title">{{ it.title }}</div>
                        <div class="contest-meta">
                          <ATag :color="phaseColor[it.phase] || 'default'">
                            {{ phaseText[it.phase] || it.phase }}
                          </ATag>
                          <span>{{ modeText[it.mode] || it.mode }}</span>
                          <span>{{ it.start_at }} ~ {{ it.end_at }}</span>
                        </div>
                      </button>
                    </div>
                  </ASpin>
                </ATabPane>

                <ATabPane
                  key="solved"
                  :tab="`通过题目${solvedPins.length ? ` (${solvedPins.length})` : ''}`"
                >
                  <AEmpty v-if="!solvedPins.length" description="暂无通过题目" />
                  <ATable
                    v-else
                    :columns="solvedColumns"
                    :data-source="solvedPins"
                    :loading="loading"
                    row-key="problem_id"
                    size="small"
                    :pagination="false"
                    :custom-row="(record: any) => ({ onClick: () => openProblem(record) })"
                    style="cursor: pointer"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.dataIndex === 'problem_key'">
                        <a @click.prevent.stop="openProblem(record)">{{ record.problem_key }}</a>
                      </template>
                      <template v-else-if="column.dataIndex === 'problem_title'">
                        <a @click.prevent.stop="openProblem(record)">{{
                          record.problem_title || '-'
                        }}</a>
                      </template>
                    </template>
                  </ATable>
                </ATabPane>

                <ATabPane key="submissions" :tab="`最近提交${total ? ` (${total})` : ''}`">
                  <ATable
                    :columns="recentColumns"
                    :data-source="recentItems"
                    :loading="tableLoading"
                    row-key="id"
                    size="small"
                    :pagination="false"
                    :locale="{ emptyText: '暂无提交记录' }"
                    :custom-row="(record: any) => ({ onClick: () => openSubmission(record) })"
                    style="cursor: pointer"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.dataIndex === 'verdict'">
                        <ATag
                          :color="verdictColor(normalizeVerdict(record.status, record.verdict))"
                        >
                          {{ verdictLabel(normalizeVerdict(record.status, record.verdict)) }}
                        </ATag>
                      </template>
                      <template v-else-if="column.dataIndex === 'problem_key'">
                        <a @click.prevent.stop="openProblem(record)">{{ record.problem_key }}</a>
                      </template>
                      <template v-else-if="column.dataIndex === 'problem_title'">
                        <a @click.prevent.stop="openProblem(record)">{{
                          record.problem_title || '-'
                        }}</a>
                      </template>
                    </template>
                  </ATable>
                </ATabPane>
              </ATabs>
            </ACard>
          </AFlex>
        </AFlex>
      </template>

      <ACard v-else-if="!loading" variant="outlined">
        <AFlex vertical align="center" :gap="16" style="padding: 48px 0">
          <AEmpty description="用户不存在或已停用" />
          <AButton type="primary" @click="router.push('/problems')">去题库</AButton>
        </AFlex>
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
.left-col {
  width: 320px;
  flex: 0 0 320px;
  min-width: 0;
}
.overview-tabs-card :deep(.ant-card-body) {
  padding-top: 8px;
}
.contest-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.contest-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 10px 12px;
  border: 1px solid #f0f0f0;
  border-radius: 8px;
  background: #fff;
  cursor: pointer;
  text-align: left;
}
.contest-item:hover {
  border-color: #91caff;
  background: #f5faff;
}
.contest-title {
  font-size: 14px;
  font-weight: 500;
  color: rgba(0, 0, 0, 0.88);
}
.contest-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}
</style>
