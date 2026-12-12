<script setup lang="ts">
/**
 * 提交详情：左右分栏（左结果/评测信息，右源码），窄屏改竖排。
 */
import { normalizeVerdict, verdictColor, verdictLabel } from '@/lib/oj/verdict'
import { message, useBreakpoint } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getSubmissionDetail } from '@/api/biz/oj'
import { CodeEditor } from '@/lib/code-editor'
import { useUserStore } from '@/stores/user'

defineOptions({ name: 'PortalStatusDetail' })

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const id = computed(() => String(route.params.id || ''))

const screens = useBreakpoint()
const isNarrow = computed(() => !screens.value?.lg)

const loading = ref(false)
const submission = ref<any>(null)
const cases = ref<any[]>([])
let timer: ReturnType<typeof setInterval> | null = null

/** 是否仍在排队/评测中，决定是否继续轮询。 */
function isPending(s: any) {
  const st = String(s?.status || '').toLowerCase()
  const v = String(s?.verdict || '')
  return (
    ['pending', 'queued', 'judging', 'running'].includes(st) || v === 'Pending' || v === 'Judging'
  )
}

const currentVerdict = computed(() =>
  normalizeVerdict(submission.value?.status, submission.value?.verdict),
)

/** 通过进度：接口 pass/total。 */
const passProgress = computed(() => {
  const pass = Number(submission.value?.pass_count)
  const total = Number(submission.value?.total_count)
  if (Number.isFinite(total) && total > 0) {
    return { pass: Number.isFinite(pass) ? pass : 0, total }
  }
  return null
})

/** 由测点列表聚合 verdict 计数（与工作台 case_stats 同形态）。 */
const caseStats = computed(() => {
  const countByVerdict = new Map<string, number>()
  const order: string[] = []
  for (const c of cases.value) {
    const v = String(c?.verdict || '').trim() || '-'
    if (!countByVerdict.has(v)) {
      order.push(v)
      countByVerdict.set(v, 0)
    }
    countByVerdict.set(v, (countByVerdict.get(v) || 0) + 1)
  }
  return order.map((verdict) => ({
    verdict,
    count: countByVerdict.get(verdict) || 0,
  }))
})

/** 结果主色 tone，驱动 hero 背景。 */
function verdictTone(v: string) {
  const key = String(v || '')
  if (key === 'AC') return 'ac'
  if (key === 'WA') return 'wa'
  if (key === 'TLE' || key === 'MLE') return 'tle'
  if (key === 'RE') return 're'
  if (key === 'CE') return 'ce'
  if (key === 'Pending' || key === 'Judging' || key === 'Queued') return 'pending'
  return 'other'
}

async function load() {
  // 1. 拉详情；终态则停轮询
  loading.value = true
  try {
    const resp = await getSubmissionDetail(id.value)
    submission.value = resp.submission
    cases.value = resp.cases || []
    if (!isPending(submission.value) && timer) {
      clearInterval(timer)
      timer = null
    }
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载失败')
  } finally {
    loading.value = false
  }
}

function copyText(text: string, tip = '已复制') {
  if (!text) {
    message.warning('无可复制内容')
    return
  }
  void navigator.clipboard.writeText(text).then(
    () => message.success(tip),
    () => message.error('复制失败'),
  )
}

onMounted(async () => {
  if (!userStore.isLogin) {
    router.replace({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  await load()
  if (isPending(submission.value)) {
    timer = setInterval(load, 2000)
  }
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="status-detail">
    <ASpin :spinning="loading && !submission">
      <template v-if="submission">
        <!-- 顶栏：题目标题 + 操作 -->
        <AFlex align="center" justify="space-between" :gap="12" wrap="wrap" class="detail-top">
          <div class="detail-problem">
            <AButton
              type="link"
              class="problem-link"
              @click="router.push(`/problems/${submission.problem_id}`)"
            >
              {{ submission.problem_key }} {{ submission.problem_title }}
            </AButton>
            <div class="detail-time">
              <template v-if="submission.user_id">
                由
                <a class="user-link" @click.prevent="router.push(`/user/${submission.user_id}`)">
                  {{ submission.nickname || '用户' }}
                </a>
                提交
              </template>
              <template v-else>由 {{ submission.nickname || '未知用户' }} 提交</template>
              <template v-if="submission.created_at"> · {{ submission.created_at }}</template>
            </div>
          </div>
          <ASpace :size="8">
            <AButton @click="router.push(`/problems/${submission.problem_id}`)">题面</AButton>
            <AButton @click="router.push('/status?mine=1')">返回列表</AButton>
          </ASpace>
        </AFlex>

        <!-- 左右分栏：左结果，右源码；窄屏竖排 -->
        <div class="detail-grid" :class="{ narrow: isNarrow }">
          <ACard variant="borderless" class="pane-card">
            <div class="result-hero" :class="`tone-${verdictTone(currentVerdict)}`">
              <AFlex align="center" justify="space-between" :gap="8">
                <div>
                  <div class="result-hero-verdict">{{ verdictLabel(currentVerdict) }}</div>
                  <div v-if="passProgress" class="result-hero-sub">
                    通过 {{ passProgress.pass }} / {{ passProgress.total }} 个测点
                  </div>
                  <div v-else-if="isPending(submission)" class="result-hero-sub">评测进行中…</div>
                </div>
                <ASpin v-if="loading || isPending(submission)" />
              </AFlex>
            </div>

            <div class="result-metrics">
              <div class="metric">
                <div class="metric-label">运行时间</div>
                <div class="metric-value">
                  {{ submission.time_ms != null ? `${submission.time_ms} ms` : '-' }}
                </div>
              </div>
              <div class="metric">
                <div class="metric-label">内存消耗</div>
                <div class="metric-value">
                  {{ submission.memory_kb != null ? `${submission.memory_kb} KB` : '-' }}
                </div>
              </div>
              <div class="metric">
                <div class="metric-label">类型</div>
                <div class="metric-value">
                  {{ submission.submit_kind === 'sample' ? '测试' : '正式' }}
                </div>
              </div>
              <div class="metric">
                <div class="metric-label">语言</div>
                <div class="metric-value">{{ submission.language || '-' }}</div>
              </div>
              <div class="metric">
                <div class="metric-label">提交编号</div>
                <div class="metric-value">#{{ submission.id }}</div>
              </div>
            </div>

            <section v-if="caseStats.length" class="result-section">
              <h4 class="result-section-title">测点统计</h4>
              <AFlex :gap="8" wrap="wrap">
                <ATag v-for="s in caseStats" :key="s.verdict" :color="verdictColor(s.verdict)">
                  {{ verdictLabel(s.verdict) }} ×{{ s.count }}
                </ATag>
              </AFlex>
            </section>
            <section v-else-if="isPending(submission)" class="result-section">
              <div class="result-empty">测点结果生成中…</div>
            </section>

            <section class="result-section result-section-last">
              <h4 class="result-section-title">评测信息</h4>
              <pre v-if="submission.judge_message" class="result-msg">{{
                submission.judge_message
              }}</pre>
              <div v-else class="result-empty">暂无评测信息</div>
            </section>
          </ACard>

          <ACard variant="borderless" class="pane-card pane-card-code">
            <AFlex align="center" justify="space-between" :gap="8" class="code-head">
              <h4 class="code-title">提交代码</h4>
              <ASpace :size="8">
                <ATag :color="submission.source_public === '1' ? 'green' : 'default'">
                  {{ submission.source_public === '1' ? '源码公开' : '源码私密' }}
                </ATag>
                <ATooltip title="复制">
                  <AButton
                    type="text"
                    size="small"
                    class="code-copy"
                    :disabled="!submission.source_code"
                    @click="copyText(submission.source_code)"
                  >
                    <template #icon><IconParkCopy /></template>
                  </AButton>
                </ATooltip>
              </ASpace>
            </AFlex>
            <div v-if="submission.source_code" class="code-viewer">
              <CodeEditor
                :model-value="submission.source_code"
                :language="submission.language || 'cpp'"
                readonly
                theme="vs-dark"
              />
            </div>
            <div v-else class="result-empty code-empty">
              {{ submission.source_public === '1' ? '暂无源码' : '源码仅提交者本人可见' }}
            </div>
          </ACard>
        </div>
      </template>
    </ASpin>
  </div>
</template>

<style scoped>
.status-detail {
  width: 100%;
  box-sizing: border-box;
  padding: 20px 20px 48px;
}
.detail-top {
  margin-bottom: 12px;
  padding: 14px 16px;
  background: #fff;
  border-radius: 8px;
}
.problem-link {
  padding: 0;
  height: auto;
  font-size: 16px;
  font-weight: 600;
}
.user-link {
  color: #1677ff;
  font-weight: 500;
}
.user-link:hover {
  text-decoration: underline;
}
.detail-time {
  margin-top: 4px;
  font-size: 13px;
  color: #8c8c8c;
}
.detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.15fr);
  gap: 12px;
  align-items: stretch;
}
.detail-grid.narrow {
  grid-template-columns: 1fr;
}
.pane-card {
  background: #fff;
  min-width: 0;
  border-radius: 8px;
  overflow: hidden;
}
.pane-card-code {
  width: 100%;
  align-self: start;
}
.pane-card :deep(.ant-card-body) {
  padding: 18px;
}
.pane-card-code :deep(.ant-card-body) {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 0;
  background: #282c34;
  border-radius: 8px;
}
.code-head {
  flex-shrink: 0;
  padding: 10px 14px;
  background: #21252b;
  border-bottom: 1px solid #181a1f;
  border-radius: 8px 8px 0 0;
}
.code-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: #d7dae0;
}
.code-copy {
  color: #abb2bf !important;
}
.code-viewer {
  height: clamp(320px, 55vh, 560px);
  min-height: 0;
  overflow: hidden;
}
.result-hero {
  padding: 16px 18px;
  background: #fafafa;
  margin-bottom: 16px;
  border-radius: 6px;
}
.result-hero-verdict {
  font-size: 22px;
  font-weight: 700;
  line-height: 1.3;
  color: #262626;
}
.result-hero-sub {
  margin-top: 6px;
  font-size: 13px;
  color: #595959;
}
.result-hero.tone-ac {
  background: #f6ffed;
}
.result-hero.tone-ac .result-hero-verdict {
  color: #389e0d;
}
.result-hero.tone-wa {
  background: #fff2f0;
}
.result-hero.tone-wa .result-hero-verdict {
  color: #cf1322;
}
.result-hero.tone-tle,
.result-hero.tone-mle {
  background: #fff7e6;
}
.result-hero.tone-tle .result-hero-verdict,
.result-hero.tone-mle .result-hero-verdict {
  color: #d46b08;
}
.result-hero.tone-re {
  background: #fff2e8;
}
.result-hero.tone-re .result-hero-verdict {
  color: #d4380d;
}
.result-hero.tone-ce {
  background: #f9f0ff;
}
.result-hero.tone-ce .result-hero-verdict {
  color: #531dab;
}
.result-hero.tone-pending {
  background: #e6f4ff;
}
.result-hero.tone-pending .result-hero-verdict {
  color: #0958d9;
}
.result-metrics {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 20px;
}
.metric {
  padding: 12px 14px;
  background: #fafafa;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
}
.metric-label {
  font-size: 12px;
  color: #8c8c8c;
}
.metric-value {
  margin-top: 4px;
  font-size: 15px;
  font-weight: 600;
  color: #262626;
  word-break: break-all;
}
.result-section {
  margin-bottom: 20px;
}
.result-section-last {
  margin-bottom: 0;
}
.result-section-title {
  margin: 0 0 10px;
  font-size: 14px;
  font-weight: 600;
  color: #262626;
}
.result-empty {
  color: #8c8c8c;
  font-size: 13px;
  padding: 4px 0;
}
.code-empty {
  padding: 16px;
  color: #9da5b4;
}
.result-msg {
  margin: 0;
  padding: 12px 14px;
  max-height: 320px;
  overflow: auto;
  background: #fafafa;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.6;
  color: #595959;
}
</style>
