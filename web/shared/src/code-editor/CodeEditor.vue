<script setup lang="ts">
/**
 * 代码编辑器（Monaco 封装）：v-model 绑定源码，按语言高亮。
 * admin / portal 共用；主题与边框由 props 适配各端视觉。
 */
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { monaco } from './monaco'

const props = withDefaults(
  defineProps<{
    modelValue: string
    language?: string
    readonly?: boolean
    /** Monaco 主题，默认黑色 vs-dark */
    theme?: 'vs' | 'vs-dark' | 'hc-black'
    /** 是否绘制边框（admin 表单场景） */
    bordered?: boolean
  }>(),
  { language: 'cpp', readonly: false, theme: 'vs-dark', bordered: false },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const containerRef = ref<HTMLElement>()
let editor: monaco.editor.IStandaloneCodeEditor | null = null
// 外部 v-model 写入时避免回环触发 update
let syncing = false

onMounted(() => {
  if (!containerRef.value) return
  editor = monaco.editor.create(containerRef.value, {
    value: props.modelValue,
    language: props.language,
    theme: props.theme,
    readOnly: props.readonly,
    automaticLayout: true,
    fontSize: 14,
    tabSize: 4,
    insertSpaces: true,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    renderLineHighlight: 'line',
    padding: { top: 8 },
  })
  editor.onDidChangeModelContent(() => {
    if (syncing || !editor) return
    emit('update:modelValue', editor.getValue())
  })
})

// 外部值变化（重置/换语言模板）时回写编辑器
watch(
  () => props.modelValue,
  (v) => {
    if (!editor || v === editor.getValue()) return
    syncing = true
    editor.setValue(v)
    syncing = false
  },
)

// 切换语言时仅改模型语言，保留内容
watch(
  () => props.language,
  (lang) => {
    const model = editor?.getModel()
    if (model) monaco.editor.setModelLanguage(model, lang)
  },
)

watch(
  () => props.theme,
  (theme) => {
    monaco.editor.setTheme(theme)
  },
)

watch(
  () => props.readonly,
  (ro) => {
    editor?.updateOptions({ readOnly: ro })
  },
)

onBeforeUnmount(() => {
  editor?.dispose()
  editor = null
})
</script>

<template>
  <div ref="containerRef" class="code-editor" :class="{ bordered }" />
</template>

<style scoped>
.code-editor {
  width: 100%;
  height: 100%;
  min-height: 0;
}

.code-editor.bordered {
  border: 1px solid var(--ant-color-border, #d9d9d9);
  border-radius: var(--app-border-radius, 0);
}
</style>
