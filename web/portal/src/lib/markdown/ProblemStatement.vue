<script setup lang="ts">
/**
 * 按 statement_format 分发题面分段展示（描述/输入/输出/提示）。
 */
import { computed } from 'vue'

import HtmlViewer from './HtmlViewer.vue'
import MdViewer from './MdViewer.vue'

const props = withDefaults(
  defineProps<{
    statementFormat?: string
    description?: string
    inputDesc?: string
    outputDesc?: string
    hint?: string
  }>(),
  {
    statementFormat: 'markdown',
    description: '',
    inputDesc: '',
    outputDesc: '',
    hint: '',
  },
)

const isHtml = computed(() => String(props.statementFormat || '').toLowerCase() === 'html')

const sections = computed(() => {
  const list: { key: string; title: string; content: string }[] = [
    { key: 'description', title: '题目描述', content: props.description || '' },
    { key: 'input', title: '输入说明', content: props.inputDesc || '' },
    { key: 'output', title: '输出说明', content: props.outputDesc || '' },
    { key: 'hint', title: '提示', content: props.hint || '' },
  ]
  return list.filter((s) => s.content.trim().length > 0)
})
</script>

<template>
  <div class="problem-statement">
    <section v-for="sec in sections" :key="sec.key" class="section">
      <h3 class="section-title">{{ sec.title }}</h3>
      <HtmlViewer v-if="isHtml" :value="sec.content" />
      <MdViewer v-else :value="sec.content" :editor-id="`ps-${sec.key}`" />
    </section>
    <div v-if="!sections.length" class="empty">暂无题面</div>
  </div>
</template>

<style scoped>
.problem-statement {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.section-title {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 600;
}
.empty {
  color: #8c8c8c;
}
</style>
