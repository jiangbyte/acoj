<script setup lang="ts">
/**
 * DOMPurify 消毒后渲染 HTML 题面，禁止裸 v-html。
 */
import DOMPurify from 'dompurify'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    value?: string
  }>(),
  { value: '' },
)

const ALLOWED_TAGS = [
  'p',
  'br',
  'hr',
  'div',
  'span',
  'pre',
  'code',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'ul',
  'ol',
  'li',
  'table',
  'thead',
  'tbody',
  'tr',
  'th',
  'td',
  'img',
  'a',
  'strong',
  'em',
  'b',
  'i',
  'u',
  'blockquote',
  'sub',
  'sup',
]

const sanitized = computed(() =>
  DOMPurify.sanitize(props.value || '', {
    ALLOWED_TAGS,
    ALLOWED_ATTR: ['href', 'src', 'alt', 'title', 'class', 'target', 'rel', 'width', 'height'],
    ALLOW_DATA_ATTR: false,
  }),
)
</script>

<template>
  <div class="html-viewer" v-html="sanitized" />
</template>

<style scoped>
.html-viewer {
  line-height: 1.7;
  word-break: break-word;
}
.html-viewer :deep(pre) {
  overflow: auto;
  padding: 12px;
  border-radius: 6px;
  background: #f6f8fa;
}
.html-viewer :deep(img) {
  max-width: 100%;
}
.html-viewer :deep(table) {
  border-collapse: collapse;
  width: 100%;
}
.html-viewer :deep(th),
.html-viewer :deep(td) {
  border: 1px solid #d0d7de;
  padding: 6px 10px;
}
</style>
