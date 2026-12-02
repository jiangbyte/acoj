<script setup lang="ts">
/**
 * 公开用户主页：左侧资料卡 + 右侧 Overview（通过题 / 最近提交），统一用 Ant Design 组件。
 */
import { normalizeVerdict, verdictColor, verdictLabel } from '@light/shared/oj/verdict'
import { message } from 'antdv-next'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { pageSubmission } from '@/api/oj'
import { getUserPublic, publicAvatarUrl } from '@/api/user'

defineOptions({ name: 'PortalUserHome' })

/** 右侧只展示少量最近动态，避免列表占满整页 */
const RECENT_LIMIT = 5
/** 拉取足够多的提交用于通过题去重 */
const FETCH_SIZE = 100

const route = useRoute()
const router = useRouter()

const userId = computed(() => String(route.params.id || '').trim())

const loading = ref(false)
const profile = ref<any>(null)
const total = ref(0)
const allItems = ref<any[]>([])
const tableLoading = ref(false)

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

const recentItems = computed(() => allItems.value.slice(0, RECENT_LIMIT))

/** 从近期提交里去重抽出已通过的题目 */
const solvedPins = computed(() => {
  const map = new Map<string, any>()
  for (const row of allItems.value) {
    const verdict = normalizeVerdict(row.status, row.verdict)
    if (verdict !== 'AC') continue
    const key = String(row.problem_key || row.problem_id || '')
    if (!key || map.has(key)) continue
    map.set(key, row)
    if (map.size >= 6) break
  }
  return [...map.values()]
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
    allItems.value = []
    total.value = 0
    return
  }
  tableLoading.value = true
  try {
    const resp = await pageSubmission({
      page: '1',
      page_size: String(FETCH_SIZE),
      user_id: String(profile.value.id),
    })
    allItems.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载提交失败')
  } finally {
    tableLoading.value = false
  }
}

async function reload() {
  await loadProfile()
  await loadSubmissions()
}

function openSubmission(record: any) {
  router.push(`/status/${record.id}`)
}

function openProblem(record: any) {
  if (!record?.problem_id) return
  router.push(`/problems/${record.problem_id}`)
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
          <!-- 左侧资料 -->
          <ACard :bordered="true" style="width: 280px; flex: 0 0 280px">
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

          <!-- 右侧 Overview -->
          <AFlex vertical :gap="16" style="flex: 1; min-width: 280px">
            <ACard
              v-if="solvedPins.length"
              title="通过题目"
              :bordered="true"
              :extra="`展示近期 ${solvedPins.length} 题`"
            >
              <ATable
                :columns="solvedColumns"
                :data-source="solvedPins"
                :loading="tableLoading"
                row-key="id"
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
                    <a @click.prevent.stop="openProblem(record)">{{ record.problem_title || '-' }}</a>
                  </template>
                </template>
              </ATable>
            </ACard>

            <ACard title="最近提交" :bordered="true" :extra="`共 ${total} 条`">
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
                    <ATag :color="verdictColor(normalizeVerdict(record.status, record.verdict))">
                      {{ verdictLabel(normalizeVerdict(record.status, record.verdict)) }}
                    </ATag>
                  </template>
                  <template v-else-if="column.dataIndex === 'problem_key'">
                    <a @click.prevent.stop="openProblem(record)">{{ record.problem_key }}</a>
                  </template>
                  <template v-else-if="column.dataIndex === 'problem_title'">
                    <a @click.prevent.stop="openProblem(record)">{{ record.problem_title || '-' }}</a>
                  </template>
                </template>
              </ATable>
            </ACard>
          </AFlex>
        </AFlex>
      </template>

      <ACard v-else-if="!loading" :bordered="true">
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
  max-width: 1200px;
  margin: 0 auto;
  padding: 24px 16px 48px;
}
</style>
