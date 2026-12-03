<script setup lang="ts">
/**
 * 竞赛提交页：竞赛题面接口 + 抽屉题单 + 顶栏计时，复用 SubmitWorkbench。
 */
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getContestDetail, getContestProblemDetail } from '@/api/biz/oj'
import SubmitWorkbench from '@/components/biz/oj/submit-workbench/index.vue'

defineOptions({ name: 'PortalContestProblem' })

const route = useRoute()
const router = useRouter()

const contestId = computed(() => String(route.params.contestId || ''))
const problemId = computed(() => String(route.params.problemId || ''))

const loading = ref(false)
const problem = ref<any>(null)
const contest = ref<any>(null)
const drawerOpen = ref(false)
const nowMs = ref(Date.now())
let tickTimer: ReturnType<typeof setInterval> | null = null

const phaseText: Record<string, string> = {
  upcoming: '未开始',
  running: '进行中',
  ended: '已结束',
}

const problems = computed(() =>
  (contest.value?.problems || []).filter((p: any) => !!p.problem_id),
)

const displayKey = computed(() => {
  const label = problem.value?.label
  if (label) return label
  return problem.value?.problem_key || ''
})

const timerText = computed(() => {
  const c = contest.value
  if (!c?.start_at || !c?.end_at) return ''
  const start = Date.parse(String(c.start_at).replace(/-/g, '/'))
  const end = Date.parse(String(c.end_at).replace(/-/g, '/'))
  if (!Number.isFinite(start) || !Number.isFinite(end)) return ''
  const now = nowMs.value
  if (now < start) return `距开始 ${formatDuration(start - now)}`
  if (now < end) return `剩余 ${formatDuration(end - now)}`
  return '已结束'
})

function formatDuration(ms: number) {
  const sec = Math.max(0, Math.floor(ms / 1000))
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  if (h > 0) return `${h}:${pad(m)}:${pad(s)}`
  return `${m}:${pad(s)}`
}

function pad(n: number) {
  return n < 10 ? `0${n}` : String(n)
}

async function loadContest() {
  if (!contestId.value) return
  try {
    contest.value = await getContestDetail(contestId.value)
    if (contest.value?.registered !== '1') {
      message.warning('请先报名竞赛')
      router.replace(`/contests/${contestId.value}`)
      return
    }
  } catch (e: unknown) {
    const err = e as { message?: string; code?: number }
    message.error(err.message || '加载竞赛失败')
    router.replace('/contests')
  }
}

async function loadProblem() {
  if (!contestId.value || !problemId.value) return
  loading.value = true
  try {
    problem.value = await getContestProblemDetail(contestId.value, problemId.value)
  } catch (e: unknown) {
    const err = e as { message?: string; code?: number }
    message.error(err.message || '无法查看赛题')
    problem.value = null
    if (err.code === 403 || err.code === 404) {
      router.replace(`/contests/${contestId.value}`)
    }
  } finally {
    loading.value = false
  }
}

function switchProblem(pid: string) {
  if (!pid || pid === problemId.value) {
    drawerOpen.value = false
    return
  }
  drawerOpen.value = false
  router.push(`/contests/${contestId.value}/problems/${pid}`)
}

function startTick() {
  stopTick()
  tickTimer = setInterval(() => {
    nowMs.value = Date.now()
  }, 1000)
}

function stopTick() {
  if (tickTimer) {
    clearInterval(tickTimer)
    tickTimer = null
  }
}

watch([contestId, problemId], async () => {
  await loadContest()
  await loadProblem()
})

onMounted(async () => {
  startTick()
  await loadContest()
  await loadProblem()
})

onBeforeUnmount(stopTick)
</script>

<template>
  <SubmitWorkbench
    :problem="problem"
    :loading="loading"
    :problem-id="problemId"
    :contest-id="contestId"
    :allow-sample="false"
    :display-key="displayKey"
    back-tooltip="返回竞赛"
    :login-redirect="`/contests/${contestId}/problems/${problemId}`"
    @back="router.push(`/contests/${contestId}`)"
  >
    <template #header-left>
      <ATooltip title="题目列表">
        <AButton type="text" size="small" class="list-btn" @click="drawerOpen = true">
          <template #icon>
            <IconParkList />
          </template>
        </AButton>
      </ATooltip>
    </template>
    <template #header-extra>
      <ATag v-if="contest?.phase" :color="contest.phase === 'running' ? 'green' : 'default'">
        {{ phaseText[contest.phase] || contest.phase }}
      </ATag>
      <ATag v-if="timerText" color="orange">{{ timerText }}</ATag>
      <ATag v-if="contest?.mode">{{ String(contest.mode).toUpperCase() }}</ATag>
    </template>
  </SubmitWorkbench>

  <ADrawer
    v-model:open="drawerOpen"
    title="题目列表"
    placement="left"
    :width="280"
    destroy-on-hidden
  >
    <div class="drawer-list">
      <button
        v-for="p in problems"
        :key="p.problem_id"
        type="button"
        class="drawer-item"
        :class="{ active: String(p.problem_id) === problemId }"
        @click="switchProblem(String(p.problem_id))"
      >
        <span class="item-label">{{ p.label }}</span>
        <span class="item-name">{{ p.problem_title || p.problem_key || '' }}</span>
      </button>
      <div v-if="!problems.length" class="drawer-empty">暂无题目</div>
    </div>
  </ADrawer>
</template>

<style scoped>
.list-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.drawer-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.drawer-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  width: 100%;
  border: none;
  background: transparent;
  text-align: left;
  padding: 10px 12px;
  cursor: pointer;
}
.drawer-item:hover {
  background: #f5f5f5;
}
.drawer-item.active {
  background: #e6f4ff;
}
.item-label {
  font-weight: 600;
  font-size: 14px;
}
.item-name {
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}
.drawer-empty {
  padding: 12px;
  color: rgba(0, 0, 0, 0.45);
  font-size: 12px;
}
</style>
