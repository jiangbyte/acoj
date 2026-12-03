<script setup lang="ts">
/**
 * 管理端题目调试：左栏编辑器 + 右栏结果，页面内部分栏滚动。
 */
import { CodeEditor } from '@light/shared/code-editor'
import {
  DEFAULT_LANGUAGE,
  filterLanguageOptions,
  STARTER_TEMPLATES,
  starterTemplate,
  SUPPORTED_LANGUAGES,
} from '@light/shared/oj/languages'
import { normalizeVerdict, verdictColor, verdictLabel } from '@light/shared/oj/verdict'
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { debugSubmit, getDebugResult, getProblemDetail } from '@/api/biz/oj-problem'

defineOptions({ name: 'OjProblemDebug' })

const route = useRoute()
const router = useRouter()
const problemId = computed(() => String(route.query.problem_id || ''))

const problemTitle = ref('')
const allowedLangs = ref<string[]>([...SUPPORTED_LANGUAGES])
const languageOptions = computed(() => filterLanguageOptions(allowedLangs.value))
const language = ref(DEFAULT_LANGUAGE)
const sourceCode = ref(starterTemplate(DEFAULT_LANGUAGE))
const submitting = ref(false)
const submittingKind = ref<'sample' | 'debug' | null>(null)
const result = ref<any>(null)
const cases = ref<any[]>([])
const resultLoading = ref(false)
let pollTimer: ReturnType<typeof setInterval> | null = null

const caseColumns = [
  { title: '#', dataIndex: 'case_key', width: 72 },
  { title: '结果', dataIndex: 'verdict', width: 110 },
  { title: '时间(ms)', dataIndex: 'time_ms', width: 90 },
  { title: '内存(KB)', dataIndex: 'memory_kb', width: 90 },
  { title: '信息', dataIndex: 'message' },
]

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function isPending(s: any) {
  const st = String(s?.status || '')
  const v = String(s?.verdict || '')
  return st === '0' || st === '1' || v === 'Pending' || v === 'Judging' || v === ''
}

async function loadProblem() {
  if (!problemId.value) return
  const data = await getProblemDetail(problemId.value)
  problemTitle.value = `${data.problem_key || ''} ${data.title || ''}`.trim()
  const langs =
    Array.isArray(data.languages) && data.languages.length
      ? data.languages.map(String)
      : [...SUPPORTED_LANGUAGES]
  allowedLangs.value = langs
  if (!langs.includes(language.value)) {
    language.value = langs[0] || DEFAULT_LANGUAGE
    sourceCode.value = starterTemplate(language.value)
  }
}

function onLanguageChange(lang: string) {
  const isTemplate = Object.values(STARTER_TEMPLATES).includes(sourceCode.value)
  if (isTemplate || !sourceCode.value.trim()) {
    sourceCode.value = starterTemplate(lang)
  }
}

async function pollResult(sid: string) {
  resultLoading.value = true
  try {
    const resp = await getDebugResult(sid)
    result.value = resp.submission
    cases.value = resp.cases || []
    if (!isPending(resp.submission)) stopPoll()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '获取结果失败')
    stopPoll()
  } finally {
    resultLoading.value = false
  }
}

async function run(kind: 'sample' | 'debug') {
  if (!sourceCode.value.trim()) {
    message.warning('请先编写代码')
    return
  }
  submitting.value = true
  submittingKind.value = kind
  stopPoll()
  try {
    const resp = await debugSubmit({
      problem_id: problemId.value,
      language: language.value,
      source_code: sourceCode.value,
      submit_kind: kind,
    })
    message.success(kind === 'sample' ? '已提交样例评测' : '已提交正式测例评测')
    await pollResult(resp.id)
    pollTimer = setInterval(() => pollResult(resp.id), 1500)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '提交失败')
  } finally {
    submitting.value = false
    submittingKind.value = null
  }
}

onMounted(async () => {
  if (!problemId.value) {
    message.warning('缺少 problem_id')
    router.replace('/oj/problem')
    return
  }
  try {
    await loadProblem()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题目失败')
  }
})

onBeforeUnmount(stopPoll)
</script>

<template>
  <div class="page">
    <ACard variant="borderless" class="card">
      <div class="head">
        <div class="title">调试自测 · {{ problemTitle || problemId }}</div>
        <ASpace>
          <AButton @click="router.push({ path: '/oj/problem/edit', query: { id: problemId } })">
            返回编辑
          </AButton>
          <AButton
            @click="router.push({ path: '/oj/problem/testcase', query: { problem_id: problemId } })"
          >
            测例管理
          </AButton>
        </ASpace>
      </div>

      <div class="toolbar">
        <ASelect
          v-model:value="language"
          class="lang"
          :options="languageOptions"
          @change="onLanguageChange"
          placeholder="请选择语言"
        />
        <ASpace>
          <AButton
            type="primary"
            :loading="submitting && submittingKind === 'sample'"
            :disabled="submitting"
            @click="run('sample')"
          >
            跑样例
          </AButton>
          <AButton
            :loading="submitting && submittingKind === 'debug'"
            :disabled="submitting"
            @click="run('debug')"
          >
            跑正式测例
          </AButton>
        </ASpace>
      </div>

      <div class="body">
        <div class="col col-editor">
          <CodeEditor v-model="sourceCode" :language="language" bordered />
        </div>
        <div class="col col-result">
          <ASpin :spinning="resultLoading" class="result-spin">
            <div class="result-scroll">
              <template v-if="result">
                <div class="block-title">评测结果</div>
                <ADescriptions bordered size="small" :column="6">
                  <ADescriptionsItem label="类型" :span="3">{{
                    result.submit_kind
                  }}</ADescriptionsItem>
                  <ADescriptionsItem label="结果" :span="3">
                    <ATag :color="verdictColor(normalizeVerdict(result.status, result.verdict))">
                      {{ verdictLabel(normalizeVerdict(result.status, result.verdict)) }}
                    </ATag>
                  </ADescriptionsItem>
                  <ADescriptionsItem label="通过" :span="2">
                    {{ result.pass_count }} / {{ result.total_count }}
                  </ADescriptionsItem>
                  <ADescriptionsItem label="时间(ms)" :span="2">{{
                    result.time_ms
                  }}</ADescriptionsItem>
                  <ADescriptionsItem label="内存(KB)" :span="2">{{
                    result.memory_kb
                  }}</ADescriptionsItem>
                  <ADescriptionsItem label="信息" :span="6">
                    {{ result.judge_message || '-' }}
                  </ADescriptionsItem>
                </ADescriptions>
                <div class="block-title">测点</div>
                <ATable
                  size="small"
                  bordered
                  :pagination="false"
                  :data-source="cases"
                  row-key="case_key"
                  :columns="caseColumns"
                  :scroll="{ x: 'max-content' }"
                >
                  <template #bodyCell="{ column, record }">
                    <template v-if="column.dataIndex === 'verdict'">
                      <ATag :color="verdictColor(record.verdict)">
                        {{ verdictLabel(record.verdict) }}
                      </ATag>
                    </template>
                  </template>
                </ATable>
              </template>
              <AEmpty v-else description="提交后在此查看评测结果" />
            </div>
          </ASpin>
        </div>
      </div>
    </ACard>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  flex-direction: column;
  padding-bottom: 10px;
}
.card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}
.card :deep(.ant-card-body) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  padding: 16px 20px;
}
.head {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.title {
  font-size: 16px;
  font-weight: 600;
}
.toolbar {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.lang {
  width: 200px;
}
.body {
  display: flex;
  flex: 1;
  min-height: 0;
  gap: 12px;
  overflow: hidden;
}
.col {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
}
.col-editor {
  flex: 1.2;
}
.col-result {
  flex: 1;
  border: 1px solid var(--ant-color-split, #f0f0f0);
  border-radius: var(--app-border-radius, 0);
}
.result-spin {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  height: 100%;
}
.result-spin :deep(.ant-spin-nested-loading),
.result-spin :deep(.ant-spin-container) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  height: 100%;
}
.result-scroll {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 12px;
}
.block-title {
  margin: 0 0 8px;
  font-weight: 600;
}
.block-title + .ant-descriptions {
  margin-bottom: 0;
}
.block-title:not(:first-child) {
  margin-top: 16px;
}
</style>
