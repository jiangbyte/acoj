<script setup lang="ts">
/**
 * OJ 题目编辑整页：布局对齐安全配置 / 存储配置（Card + Tabs + 底栏）。
 */
import { HtmlViewer, MdEditor } from '@/lib/markdown'
import { LANGUAGE_OPTIONS, SUPPORTED_LANGUAGES } from '@/lib/oj/languages'
import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { listCategoryOptions } from '@/api/biz/oj-category'
import { createProblem, getProblemDetail, updateProblem } from '@/api/biz/oj-problem'
import { listTagOptions } from '@/api/biz/oj-tag'

defineOptions({ name: 'OjProblemEdit' })

const route = useRoute()
const router = useRouter()
const editingId = computed(() => (route.query.id ? String(route.query.id) : ''))
const pageTitle = computed(() => (editingId.value ? '编辑题目' : '新建题目'))
const saving = ref(false)
const loading = ref(false)
const activeTab = ref('basic')

const difficultyOptions = [
  { label: '入门', value: '1' },
  { label: '普及', value: '2' },
  { label: '提高', value: '3' },
  { label: '省选', value: '4' },
  { label: 'NOI', value: '5' },
]
const statusOptions = [
  { label: '草稿', value: '0' },
  { label: '已发布', value: '1' },
  { label: '下线', value: '2' },
]
const visibilityOptions = [
  { label: '公开', value: '0' },
  { label: '私有（仅竞赛等）', value: '1' },
]
const formatOptions = [
  { label: 'Markdown', value: 'markdown' },
  { label: 'HTML', value: 'html' },
]
const languageOptions = LANGUAGE_OPTIONS
const categoryOptions = ref<{ label: string; value: string }[]>([])
const tagOptions = ref<{ label: string; value: string }[]>([])

const formRef = ref()
type ProblemSample = {
  _key: number
  input_text: string
  output_text: string
  sort: string
}
let sampleSequence = 0

function createSample(input_text = '', output_text = '', sort = ''): ProblemSample {
  sampleSequence += 1
  return {
    _key: sampleSequence,
    input_text,
    output_text,
    sort,
  }
}

const formState = reactive({
  problem_key: '',
  title: '',
  statement_format: 'markdown',
  description: '',
  input_desc: '',
  output_desc: '',
  hint: '',
  time_limit_ms: '1000',
  memory_limit_mb: '256',
  output_limit_kb: '64',
  difficulty: '1',
  source: '',
  category_id: undefined as string | undefined,
  status: '0',
  visibility: '0',
  languages: [...SUPPORTED_LANGUAGES] as string[],
  tags: [] as string[],
  samples: [] as ProblemSample[],
})

const sampleColumns = [
  { title: '序号', key: 'index', width: 64, align: 'center' as const },
  { title: '输入', key: 'input_text', width: '42%' },
  { title: '输出', key: 'output_text', width: '42%' },
  { title: '操作', key: 'action', width: 120, align: 'center' as const },
]

/** 加载分类/标签下拉（problem:page 即可，不依赖 category/tag 管理权限）。 */
async function loadMetaOptions() {
  try {
    const [cats, tags] = await Promise.all([listCategoryOptions(), listTagOptions()])
    categoryOptions.value = (cats.items || []).map((c: any) => ({
      label: c.name,
      value: String(c.id),
    }))
    tagOptions.value = (tags.items || []).map((t: any) => ({
      label: t.name,
      value: String(t.name),
    }))
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载分类/标签失败')
    categoryOptions.value = []
    tagOptions.value = []
  }
}

function addSample() {
  formState.samples.push(createSample('', '', String(formState.samples.length + 1)))
}

function removeSample(idx: number) {
  formState.samples.splice(idx, 1)
  formState.samples.forEach((sample, index) => {
    sample.sort = String(index + 1)
  })
}

function sampleRowKey(record: ProblemSample) {
  return record._key
}

const sampleEditorOpen = ref(false)
const editingSampleIndex = ref<number | null>(null)
const sampleDraft = reactive({
  input_text: '',
  output_text: '',
})
const sampleEditorTitle = computed(() =>
  editingSampleIndex.value === null ? '添加样例' : `编辑样例 ${editingSampleIndex.value + 1}`,
)

function openSampleEditor(index?: number) {
  editingSampleIndex.value = index ?? null
  const source = index === undefined ? undefined : formState.samples[index]
  sampleDraft.input_text = source?.input_text || ''
  sampleDraft.output_text = source?.output_text || ''
  sampleEditorOpen.value = true
}

function saveSampleEditor() {
  if (editingSampleIndex.value === null) {
    formState.samples.push(
      createSample(
        sampleDraft.input_text,
        sampleDraft.output_text,
        String(formState.samples.length + 1),
      ),
    )
  } else {
    const sample = formState.samples[editingSampleIndex.value]
    if (sample) {
      sample.input_text = sampleDraft.input_text
      sample.output_text = sampleDraft.output_text
    }
  }
  sampleEditorOpen.value = false
}

async function loadDetail() {
  if (!editingId.value) {
    if (!formState.samples.length) addSample()
    return
  }
  loading.value = true
  try {
    const data = await getProblemDetail(editingId.value)
    Object.assign(formState, {
      problem_key: data.problem_key || '',
      title: data.title || '',
      statement_format: data.statement_format || 'markdown',
      description: data.description || '',
      input_desc: data.input_desc || '',
      output_desc: data.output_desc || '',
      hint: data.hint || '',
      time_limit_ms: data.time_limit_ms || '1000',
      memory_limit_mb: data.memory_limit_mb || '256',
      output_limit_kb: data.output_limit_kb || '64',
      difficulty: data.difficulty || '1',
      source: data.source || '',
      category_id:
        data.category_id && data.category_id !== '0' ? String(data.category_id) : undefined,
      status: data.status || '0',
      visibility: data.visibility || '0',
      languages:
        Array.isArray(data.languages) && data.languages.length
          ? data.languages.map(String)
          : [...SUPPORTED_LANGUAGES],
      tags: data.tags || [],
      samples: (data.samples || []).map((s: any, i: number) =>
        createSample(s.input_text || '', s.output_text || '', s.sort || String(i + 1)),
      ),
    })
    if (!formState.samples.length) addSample()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载题目失败')
  } finally {
    loading.value = false
  }
}

async function save(publish?: boolean) {
  try {
    await formRef.value?.validate()
  } catch {
    activeTab.value = 'basic'
    return
  }
  saving.value = true
  try {
    const payload: any = {
      problem_key: formState.problem_key || undefined,
      title: formState.title,
      statement_format: formState.statement_format,
      description: formState.description,
      input_desc: formState.input_desc,
      output_desc: formState.output_desc,
      hint: formState.hint,
      time_limit_ms: formState.time_limit_ms,
      memory_limit_mb: formState.memory_limit_mb,
      output_limit_kb: formState.output_limit_kb,
      difficulty: formState.difficulty,
      source: formState.source,
      category_id: formState.category_id || '0',
      status: publish ? '1' : formState.status,
      visibility: formState.visibility || '0',
      languages: formState.languages?.length ? formState.languages : [],
      tags: formState.tags,
      samples: formState.samples.map((s, i) => ({
        input_text: s.input_text,
        output_text: s.output_text,
        sort: s.sort || String(i + 1),
      })),
    }
    if (editingId.value) {
      await updateProblem({ id: editingId.value, ...payload })
      message.success(publish ? '已保存并发布' : '保存成功')
    } else {
      const resp = await createProblem(payload)
      message.success(publish ? '已创建并发布' : '创建成功')
      if (resp?.id) {
        await router.replace({ path: '/oj/problem/edit', query: { id: resp.id } })
      }
    }
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    saving.value = false
  }
}

function goTestcase() {
  if (!editingId.value) {
    message.warning('请先保存题目')
    return
  }
  router.push({ path: '/oj/problem/testcase', query: { problem_id: editingId.value } })
}

function goDebug() {
  if (!editingId.value) {
    message.warning('请先保存题目')
    return
  }
  router.push({ path: '/oj/problem/debug', query: { problem_id: editingId.value } })
}

function goBack() {
  router.push('/oj/problem')
}

onMounted(async () => {
  await loadMetaOptions()
  await loadDetail()
})
</script>

<template>
  <div class="page">
    <ASpin :spinning="loading" class="page-spin">
      <ACard variant="borderless" class="form-card">
        <AForm ref="formRef" :model="formState" layout="vertical" class="sec-form">
          <div class="sec-body">
            <div class="page-head">
              <div class="page-title">{{ pageTitle }}</div>
            </div>

            <ATabs v-model:active-key="activeTab" class="top-tabs" tab-position="top">
              <ATabPane key="basic" tab="基本信息" force-render>
                <div class="panel">
                  <div class="section-title">基本信息</div>
                  <ARow :gutter="[16, 4]">
                    <ACol :xs="24" :sm="8" :lg="6">
                      <AFormItem label="题号" name="problem_key">
                        <AInput
                          v-model:value="formState.problem_key"
                          class="field-control"
                          placeholder="可选，空则自动生成"
                          allow-clear
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="16" :lg="18">
                      <AFormItem
                        label="标题"
                        name="title"
                        :rules="[{ required: true, message: '请输入标题' }]"
                      >
                        <AInput
                          v-model:value="formState.title"
                          class="field-control"
                          :maxlength="200"
                          show-count
                          allow-clear
                          placeholder="请输入标题"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="难度" name="difficulty">
                        <ASelect
                          v-model:value="formState.difficulty"
                          class="field-control"
                          :options="difficultyOptions"
                          placeholder="请选择难度"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="状态" name="status">
                        <ASelect
                          v-model:value="formState.status"
                          class="field-control"
                          :options="statusOptions"
                          placeholder="请选择状态"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="可见性" name="visibility">
                        <ASelect
                          v-model:value="formState.visibility"
                          class="field-control"
                          :options="visibilityOptions"
                          placeholder="请选择可见性"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="分类" name="category_id">
                        <ASelect
                          v-model:value="formState.category_id"
                          class="field-control"
                          allow-clear
                          placeholder="未分类"
                          :options="categoryOptions"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="时限(ms)" name="time_limit_ms">
                        <AInput
                          v-model:value="formState.time_limit_ms"
                          class="field-control"
                          placeholder="请输入时间限制（ms）"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="内存(MB)" name="memory_limit_mb">
                        <AInput
                          v-model:value="formState.memory_limit_mb"
                          class="field-control"
                          placeholder="请输入内存限制（MB）"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="输出限制(KB)" name="output_limit_kb">
                        <AInput
                          v-model:value="formState.output_limit_kb"
                          class="field-control"
                          placeholder="请输入输出限制（KB）"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="12" :lg="6">
                      <AFormItem label="允许语言" name="languages">
                        <ASelect
                          v-model:value="formState.languages"
                          class="field-control"
                          mode="multiple"
                          placeholder="空=全部语言"
                          :options="languageOptions"
                          :max-tag-count="3"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="8" :lg="8">
                      <AFormItem label="来源" name="source">
                        <AInput
                          v-model:value="formState.source"
                          class="field-control"
                          allow-clear
                          placeholder="请输入来源"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :xs="24" :sm="16" :lg="16">
                      <AFormItem label="标签" name="tags">
                        <ASelect
                          v-model:value="formState.tags"
                          class="field-tags"
                          mode="multiple"
                          placeholder="从标签库多选"
                          style="width: 100%"
                          :options="tagOptions"
                          :max-tag-count="8"
                        />
                      </AFormItem>
                    </ACol>
                  </ARow>
                </div>
              </ATabPane>

              <ATabPane key="statement" tab="题面" force-render>
                <div class="panel">
                  <div class="section-title">题面</div>
                  <AFormItem label="题面格式" name="statement_format">
                    <ASelect
                      v-model:value="formState.statement_format"
                      class="field-control"
                      :options="formatOptions"
                      placeholder="请选择题面格式"
                    />
                  </AFormItem>
                  <template v-if="formState.statement_format === 'markdown'">
                    <AFormItem label="题目描述">
                      <MdEditor
                        v-model="formState.description"
                        editor-id="edit-desc"
                        height="320px"
                      />
                    </AFormItem>
                    <AFormItem label="输入说明">
                      <MdEditor
                        v-model="formState.input_desc"
                        editor-id="edit-input"
                        height="220px"
                      />
                    </AFormItem>
                    <AFormItem label="输出说明">
                      <MdEditor
                        v-model="formState.output_desc"
                        editor-id="edit-output"
                        height="220px"
                      />
                    </AFormItem>
                    <AFormItem label="提示">
                      <MdEditor v-model="formState.hint" editor-id="edit-hint" height="180px" />
                    </AFormItem>
                  </template>
                  <template v-else>
                    <AAlert
                      type="info"
                      show-icon
                      message="HTML 题面多来自 FPS 导入；下方可编辑源码并预览。"
                      style="margin-bottom: 12px"
                    />
                    <AFormItem label="题目描述">
                      <ATextarea
                        v-model:value="formState.description"
                        :rows="8"
                        placeholder="请输入描述"
                      />
                      <HtmlViewer :value="formState.description" class="preview" />
                    </AFormItem>
                    <AFormItem label="输入说明">
                      <ATextarea
                        v-model:value="formState.input_desc"
                        :rows="4"
                        placeholder="请输入输入说明"
                      />
                    </AFormItem>
                    <AFormItem label="输出说明">
                      <ATextarea
                        v-model:value="formState.output_desc"
                        :rows="4"
                        placeholder="请输入输出说明"
                      />
                    </AFormItem>
                    <AFormItem label="提示">
                      <ATextarea
                        v-model:value="formState.hint"
                        :rows="3"
                        placeholder="请输入提示"
                      />
                    </AFormItem>
                  </template>
                </div>
              </ATabPane>

              <ATabPane key="samples" tab="样例" force-render>
                <div class="panel">
                  <div class="sample-toolbar">
                    <div>
                      <div class="section-title">样例</div>
                      <span class="sample-count">共 {{ formState.samples.length }} 个样例</span>
                    </div>
                    <AButton @click="openSampleEditor()">
                      <template #icon>
                        <IconParkPlus />
                      </template>
                      添加样例
                    </AButton>
                  </div>
                  <ATable
                    :columns="sampleColumns"
                    :data-source="formState.samples"
                    :pagination="false"
                    :row-key="sampleRowKey"
                    :scroll="{ x: 760 }"
                    class="sample-table"
                    size="small"
                    bordered
                  >
                    <template #bodyCell="{ column, record, index }">
                      <template v-if="column.key === 'index'">
                        {{ index + 1 }}
                      </template>
                      <template v-else-if="column.key === 'input_text'">
                        <EllipsisText :text="record.input_text" empty="（空）" />
                      </template>
                      <template v-else-if="column.key === 'output_text'">
                        <EllipsisText :text="record.output_text" empty="（空）" />
                      </template>
                      <template v-else-if="column.key === 'action'">
                        <AButton type="link" size="small" @click="openSampleEditor(index)">
                          编辑
                        </AButton>
                        <AButton type="link" size="small" danger @click="removeSample(index)">
                          删除
                        </AButton>
                      </template>
                    </template>
                  </ATable>
                </div>
              </ATabPane>
            </ATabs>
          </div>

          <div class="sec-footer">
            <ASpace>
              <AButton type="primary" :loading="saving" @click="save(true)">保存并发布</AButton>
              <AButton :loading="saving" @click="save(false)">保存草稿</AButton>
              <AButton v-if="editingId" @click="goTestcase">测例管理</AButton>
              <AButton v-if="editingId" @click="goDebug">调试自测</AButton>
              <AButton @click="goBack">返回列表</AButton>
            </ASpace>
          </div>
        </AForm>
      </ACard>
    </ASpin>

    <AModal
      v-model:open="sampleEditorOpen"
      :title="sampleEditorTitle"
      destroy-on-hidden
      width="860px"
      @ok="saveSampleEditor"
    >
      <AForm layout="vertical">
        <ARow :gutter="16">
          <ACol :xs="24" :md="12">
            <AFormItem label="输入">
              <ATextarea
                v-model:value="sampleDraft.input_text"
                :rows="12"
                class="mono"
                placeholder="请输入样例输入"
              />
            </AFormItem>
          </ACol>
          <ACol :xs="24" :md="12">
            <AFormItem label="输出">
              <ATextarea
                v-model:value="sampleDraft.output_text"
                :rows="12"
                class="mono"
                placeholder="请输入样例输出"
              />
            </AFormItem>
          </ACol>
        </ARow>
      </AForm>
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
  overflow-x: hidden;
  overflow-y: auto;
}

.sec-footer {
  flex-shrink: 0;
  padding-top: 12px;
  border-top: 1px solid var(--ant-color-split, #f0f0f0);
}

.page-head {
  margin-bottom: 4px;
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

.field-control {
  width: 100%;
}

.field-tags {
  width: 100%;
}

.sample-toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 12px;
}

.sample-toolbar .section-title {
  margin-bottom: 2px;
}

.sample-count {
  color: rgb(0 0 0 / 45%);
  font-size: 12px;
}

.sample-table :deep(.ant-table) {
  border-radius: 0;
}

.mono :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.preview {
  margin-top: 8px;
  padding: 12px;
  border: 1px dashed #d9d9d9;
  border-radius: var(--app-border-radius, 0);
}
</style>
