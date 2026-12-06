<script setup lang="ts">
/**
 * md-editor-v3 只读预览封装，与编辑器同套渲染。
 */
import { MdPreview } from 'md-editor-v3'
import 'md-editor-v3/lib/style.css'

withDefaults(
  defineProps<{
    value?: string
    editorId?: string
  }>(),
  {
    value: '',
    editorId: 'acoj-md-viewer',
  },
)
</script>

<template>
  <MdPreview
    :id="editorId"
    :model-value="value || ''"
    language="zh-CN"
    theme="light"
    preview-theme="default"
    code-theme="github"
  />
</template>
