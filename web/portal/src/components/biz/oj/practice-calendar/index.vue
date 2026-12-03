<script setup lang="ts">
/**
 * 刷题月历：固定当月迷你日历，无年月切换；有提交日在日期下方打绿点。
 */
import { message } from 'antdv-next'
import type { Dayjs } from 'dayjs'
import dayjs from 'dayjs'
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { getSubmissionCalendar } from '@/api/biz/oj'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()

const now = dayjs()
/** 固定当月，不允许切面板 */
const value = ref<Dayjs>(now)
const loading = ref(false)
const countByDate = ref<Record<string, number>>({})

async function loadMonth() {
  // 1. 未登录清空标记，避免残留上一次账号数据
  if (!userStore.isLogin) {
    countByDate.value = {}
    return
  }
  // 2. 只拉当月提交日历
  const from = now.startOf('month').format('YYYY-MM-DD')
  const to = now.endOf('month').format('YYYY-MM-DD')
  loading.value = true
  try {
    const resp = await getSubmissionCalendar({ from, to })
    const map: Record<string, number> = {}
    for (const it of resp.items || []) {
      map[String(it.date)] = Number(it.count || 0)
    }
    countByDate.value = map
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载刷题日历失败')
  } finally {
    loading.value = false
  }
}

function dayCount(date: Dayjs) {
  return countByDate.value[date.format('YYYY-MM-DD')] || 0
}

/** 隐藏 Ant 默认年月选择与月/年切换 */
function emptyHeader() {
  return null
}

/**
 * 点到上/下月日期时不切月，避免 validRange 禁用底形成灰色直角条。
 */
function onSelect(date: string | Dayjs) {
  const d = dayjs(date as any)
  // 1. 非本月则保持当前选中，不跳转面板
  if (!d.isSame(now, 'month')) {
    value.value = value.value.isSame(now, 'month') ? value.value : now
    return
  }
  // 2. 本月日期正常选中
  value.value = d
}

function onPanelChange() {
  // 强制面板留在当月
  if (!value.value.isSame(now, 'month')) {
    value.value = now
  }
}

watch(
  () => userStore.isLogin,
  () => {
    void loadMonth()
  },
)

onMounted(() => {
  void loadMonth()
})
</script>

<template>
  <ASpin :spinning="loading">
    <AEmpty
      v-if="!userStore.isLogin"
      description="登录后查看刷题日历"
      :image-style="{ height: '48px' }"
    >
      <AButton type="link" size="small" @click="router.push('/login')">去登录</AButton>
    </AEmpty>
    <ACalendar
      v-else
      v-model:value="value"
      class="practice-calendar"
      mode="month"
      :fullscreen="false"
      :header-render="emptyHeader"
      @select="onSelect"
      @panelChange="onPanelChange"
    >
      <!-- 只往 date-content 塞标记，保留 Ant 默认单元格，避免列宽被 Badge 撑乱 -->
      <template #dateCellRender="{ date }">
        <span
          v-if="dayCount(dayjs(date)) > 0"
          class="practice-cal-dot"
          :title="`${dayCount(dayjs(date))} 次`"
        />
      </template>
    </ACalendar>
  </ASpin>
</template>

<style scoped>
/* 去掉区间禁用条，避免连成灰色直角块 */
:deep(.practice-calendar .ant-picker-cell::before) {
  display: none;
}

/* 提交日绿点绝对贴在数字下方，不参与流式布局 */
:deep(.practice-calendar.ant-picker-calendar-mini .ant-picker-calendar-date) {
  position: relative;
}

:deep(.practice-calendar.ant-picker-calendar-mini .ant-picker-calendar-date-content) {
  position: absolute;
  inset-inline: 0;
  bottom: 2px;
  height: 0;
  line-height: 0;
  overflow: visible;
  text-align: center;
  pointer-events: none;
}

.practice-cal-dot {
  display: inline-block;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--ant-color-success, #52c41a);
  vertical-align: top;
}
</style>
