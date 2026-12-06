<script setup lang="ts">
/**
 * md-editor-v3 编辑器薄封装：统一中文与样式，禁止业务页直连。
 */
import { MdEditor as BaseMdEditor, config } from 'md-editor-v3'
import { computed } from 'vue'
import 'md-editor-v3/lib/style.css'

config({
  editorConfig: {
    languageUserDefined: {},
  },
})

const props = withDefaults(
  defineProps<{
    modelValue?: string
    height?: string
    placeholder?: string
    disabled?: boolean
    editorId?: string
  }>(),
  {
    modelValue: '',
    height: '420px',
    placeholder: '请输入 Markdown',
    disabled: false,
    editorId: 'acoj-md-editor',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const text = computed({
  get: () => props.modelValue ?? '',
  set: (v: string) => emit('update:modelValue', v),
})
</script>

<template>
  <BaseMdEditor
    v-model="text"
    :id="editorId"
    language="zh-CN"
    theme="light"
    preview-theme="default"
    code-theme="github"
    :placeholder="placeholder"
    :disabled="disabled"
    :style="{ height }"
  />
</template>
