<script setup lang="ts">
/**
 * 门户竞赛列表：阶段筛选 + 右侧近期我的竞赛。
 */
import { message } from 'antdv-next'
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { pageContest, pageMineContest } from '@/api/biz/oj'
import { useUserStore } from '@/stores/user'

defineOptions({ name: 'PortalContestList' })

const router = useRouter()
const userStore = useUserStore()

/** 空串表示全部，避免 Radio 的 undefined 值不稳定 */
const phase = ref('')
const pageNum = ref(1)
const pageSize = ref(20)
const total = ref(0)
const loading = ref(false)
const items = ref<any[]>([])

const mineLoading = ref(false)
const mineItems = ref<any[]>([])

const phaseText: Record<string, string> = {
  upcoming: '未开始',
  running: '进行中',
  ended: '已结束',
}
const phaseColor: Record<string, string> = {
  upcoming: 'blue',
  running: 'green',
  ended: 'default',
}
const modeText: Record<string, string> = { acm: 'ACM', oi: 'OI', ioi: 'IOI', homework: '作业' }

const phaseOptions = [
  { label: '全部', value: '' },
  { label: '未开始', value: 'upcoming' },
  { label: '进行中', value: 'running' },
  { label: '已结束', value: 'ended' },
]

const columns = [
  { title: '标题', dataIndex: 'title' },
  { title: '模式', dataIndex: 'mode', width: 90 },
  { title: '阶段', dataIndex: 'phase', width: 100 },
  { title: '时间', dataIndex: 'time_range', width: 320 },
  { title: '题数', dataIndex: 'problem_count', width: 70 },
  { title: '报名', dataIndex: 'register_count', width: 70 },
  { title: '', dataIndex: 'registered', width: 90 },
]

async function loadData() {
  loading.value = true
  try {
    const resp = await pageContest({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      phase: phase.value || undefined,
    })
    items.value = (resp.items || []).map((it: any) => ({
      ...it,
      time_range: `${it.start_at || ''} ~ ${it.end_at || ''}`,
    }))
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载竞赛失败')
  } finally {
    loading.value = false
  }
}

async function loadMine() {
  if (!userStore.isLogin) {
    mineItems.value = []
    return
  }
  mineLoading.value = true
  try {
    const resp = await pageMineContest({ page: '1', page_size: '8' })
    mineItems.value = resp.items || []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载我的竞赛失败')
  } finally {
    mineLoading.value = false
  }
}

function onPhaseChange() {
  pageNum.value = 1
  loadData()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function openDetail(record: any) {
  router.push(`/contests/${record.id}`)
}

watch(
  () => userStore.isLogin,
  () => {
    void loadMine()
  },
)

onMounted(() => {
  loadData()
  void loadMine()
})
</script>

<template>
  <div class="oj-page">
    <div class="layout">
      <ACard title="竞赛" variant="outlined" class="main-card">
        <template #extra>
          <ARadioGroup
            v-model:value="phase"
            option-type="button"
            :options="phaseOptions"
            @change="onPhaseChange"
          />
        </template>

        <ATable
          :columns="columns"
          :data-source="items"
          :loading="loading"
          row-key="id"
          size="middle"
          :pagination="false"
          :scroll="{ x: 720 }"
          class="contest-table"
          :custom-row="(record: any) => ({ onClick: () => openDetail(record) })"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.dataIndex === 'title'">
              <a class="title-link" @click.prevent="openDetail(record)">{{ record.title }}</a>
            </template>
            <template v-else-if="column.dataIndex === 'mode'">
              {{ modeText[record.mode] || record.mode }}
            </template>
            <template v-else-if="column.dataIndex === 'phase'">
              <ATag :color="phaseColor[record.phase] || 'default'">
                {{ phaseText[record.phase] || record.phase }}
              </ATag>
            </template>
            <template v-else-if="column.dataIndex === 'registered'">
              <ATag v-if="record.registered === '1'" color="green">已报名</ATag>
            </template>
          </template>
        </ATable>

        <div class="pager">
          <APagination
            v-model:current="pageNum"
            v-model:page-size="pageSize"
            :total="total"
            show-size-changer
            :show-total="(t: number) => `共 ${t} 条`"
            @change="onPageChange"
          />
        </div>
      </ACard>

      <ACard title="近期我的竞赛" size="small" variant="outlined" class="side-card">
        <ASpin :spinning="mineLoading">
          <div v-if="!userStore.isLogin" class="side-guest">
            <AEmpty description="登录后查看" :image-style="{ height: '40px' }" />
            <AButton type="link" size="small" @click="router.push('/login')">去登录</AButton>
          </div>
          <AEmpty v-else-if="!mineItems.length" description="暂无报名的竞赛" />
          <div v-else class="mine-list">
            <button
              v-for="it in mineItems"
              :key="it.id"
              type="button"
              class="mine-item"
              @click="openDetail(it)"
            >
              <div class="mine-title">{{ it.title }}</div>
              <div class="mine-meta">
                <ATag :color="phaseColor[it.phase] || 'default'">
                  {{ phaseText[it.phase] || it.phase }}
                </ATag>
                <span>{{ modeText[it.mode] || it.mode }}</span>
              </div>
            </button>
          </div>
        </ASpin>
      </ACard>
    </div>
  </div>
</template>

<style scoped>
.oj-page {
  width: 100%;
  box-sizing: border-box;
  padding: 24px 20px 48px;
}
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 16px;
  align-items: start;
}
.main-card {
  min-width: 0;
}
.title-link {
  color: inherit;
  font-weight: 500;
}
.title-link:hover {
  color: #1677ff;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
.contest-table :deep(.ant-table-row) {
  cursor: pointer;
}
.side-guest {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 8px 0;
}
.mine-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.mine-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 10px;
  border: 1px solid #f0f0f0;
  border-radius: 8px;
  background: #fff;
  cursor: pointer;
  text-align: left;
}
.mine-item:hover {
  border-color: #91caff;
  background: #f5faff;
}
.mine-title {
  font-size: 13px;
  font-weight: 500;
  color: rgba(0, 0, 0, 0.88);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mine-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}
@media (max-width: 900px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>
