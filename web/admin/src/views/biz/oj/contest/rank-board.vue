<script setup lang="ts">
/**
 * 管理端榜单投屏页：无 Layout；5s 短轮询；支持浏览器全屏。
 */
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'

import { getContestDetail, pageContestRank } from '@/api/biz/oj-contest'
import ContestRankBoard from '@/components/biz/oj/contest-rank-board/index.vue'

defineOptions({ name: 'OjContestRankBoardDisplay' })

const route = useRoute()
const contestId = computed(() => String(route.query.id || ''))

const title = ref('')
const mode = ref('acm')
const startAt = ref('')
const loading = ref(false)
const labels = ref<string[]>([])
const rows = ref<any[]>([])
const labelScores = ref<Record<string, number>>({})
const meta = ref({ frozen: '0', freeze_at: '', mode: '' })
const lastRefreshAt = ref('')
const isFs = ref(false)
let pollTimer: ReturnType<typeof setInterval> | null = null

const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', ioi: 'IOI', homework: '作业' }

async function loadDetailMeta() {
  if (!contestId.value) return
  const d = await getContestDetail(contestId.value)
  title.value = d.title || ''
  mode.value = d.mode || 'acm'
  startAt.value = d.start_at || ''
  const map: Record<string, number> = {}
  for (const p of d.problems || []) {
    if (p?.label) map[String(p.label)] = Number(p.score) || 100
  }
  labelScores.value = map
}

async function loadRank() {
  if (!contestId.value) return
  loading.value = true
  try {
    const resp = await pageContestRank({
      contest_id: contestId.value,
      page: '1',
      page_size: '100',
    })
    labels.value = resp.problem_labels || []
    rows.value = resp.items || []
    meta.value = {
      mode: resp.mode || mode.value,
      frozen: resp.frozen || '0',
      freeze_at: resp.freeze_at || '',
    }
    lastRefreshAt.value = new Date().toLocaleTimeString()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载榜单失败')
  } finally {
    loading.value = false
  }
}

function clearPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function startPoll() {
  clearPoll()
  pollTimer = setInterval(() => {
    void loadRank()
  }, 5000)
}

async function toggleBrowserFullscreen() {
  try {
    if (!document.fullscreenElement) {
      await document.documentElement.requestFullscreen()
      isFs.value = true
    } else {
      await document.exitFullscreen()
      isFs.value = false
    }
  } catch {
    message.warning('当前环境无法进入浏览器全屏')
  }
}

function onFsChange() {
  isFs.value = !!document.fullscreenElement
}

onMounted(async () => {
  if (!contestId.value) {
    message.error('缺少竞赛 ID')
    return
  }
  document.addEventListener('fullscreenchange', onFsChange)
  try {
    await loadDetailMeta()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载竞赛失败')
    return
  }
  await loadRank()
  startPoll()
})

onBeforeUnmount(() => {
  clearPoll()
  document.removeEventListener('fullscreenchange', onFsChange)
})
</script>

<template>
  <div class="rank-display">
    <div class="rank-display-bar">
      <div class="rank-display-meta">
        <span class="title-text">{{ title || '榜单' }}</span>
        <ATag v-if="meta.mode || mode">{{ modeText[meta.mode || mode] || meta.mode || mode }}</ATag>
        <ATag v-if="meta.frozen === '1'" color="orange">封榜中 {{ meta.freeze_at }}</ATag>
        <span v-if="lastRefreshAt" class="refresh-hint">刷新于 {{ lastRefreshAt }}</span>
      </div>
      <ASpace>
        <AButton @click="loadRank">刷新</AButton>
        <AButton type="primary" ghost @click="toggleBrowserFullscreen">
          {{ isFs ? '退出全屏' : '浏览器全屏' }}
        </AButton>
      </ASpace>
    </div>
    <div class="rank-display-body">
      <ContestRankBoard
        :mode="meta.mode || mode"
        :labels="labels"
        :rows="rows"
        :loading="loading"
        :start-at="startAt"
        :label-scores="labelScores"
        scroll-x="max-content"
        bordered
      />
    </div>
  </div>
</template>

<style scoped>
.rank-display {
  display: flex;
  flex-direction: column;
  height: 100vh;
  min-height: 0;
  padding: 12px 16px;
  box-sizing: border-box;
  background: #fff;
}
.rank-display-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-shrink: 0;
}
.rank-display-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.title-text {
  font-size: 18px;
  font-weight: 600;
}
.refresh-hint {
  color: rgba(0, 0, 0, 0.45);
  font-size: 13px;
}
.rank-display-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
}
</style>
