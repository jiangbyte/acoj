<script setup lang="ts">
/**
 * 管理端滚榜投屏页：无 Layout；整页播放；支持浏览器全屏。
 */
import { message } from 'antdv-next'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'

import { getContestDetail, getContestRankScroll } from '@/api/biz/oj-contest'
import ContestScrollboard from '@/components/biz/oj/contest-scrollboard/index.vue'

defineOptions({ name: 'OjContestScrollBoardDisplay' })

const route = useRoute()
const contestId = computed(() => String(route.query.id || ''))

const title = ref('')
const startAt = ref('')
const isFs = ref(false)
const ready = ref(false)

async function loadData() {
  return getContestRankScroll(contestId.value)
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
    const d = await getContestDetail(contestId.value)
    title.value = d.title || '滚榜'
    startAt.value = d.start_at || ''
    ready.value = true
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载竞赛失败')
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('fullscreenchange', onFsChange)
})
</script>

<template>
  <ContestScrollboard
    v-if="ready"
    variant="page"
    :title="title"
    :start-at="startAt"
    :load-data="loadData"
  >
    <template #extra>
      <AButton type="primary" ghost @click="toggleBrowserFullscreen">
        {{ isFs ? '退出全屏' : '浏览器全屏' }}
      </AButton>
    </template>
  </ContestScrollboard>
</template>
