<script setup lang="ts">
/**
 * 用户空间：仅 OJ 相关「我的提交 / 题目 / 竞赛」，与账号设置分离。
 * 全高纯白 + 左右分割线，与账号设置同构。
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import ContestsPanel from '@/views/profile/panels/contests-panel.vue'
import ProblemsPanel from '@/views/profile/panels/problems-panel.vue'
import SubmissionsPanel from '@/views/profile/panels/submissions-panel.vue'

defineOptions({ name: 'PortalUserSpace' })

type PanelKey = 'submissions' | 'problems' | 'contests'

const route = useRoute()
const router = useRouter()

const menus: { key: PanelKey; label: string; icon: string }[] = [
  { key: 'submissions', label: '我的提交', icon: 'code' },
  { key: 'problems', label: '我的题目', icon: 'book' },
  { key: 'contests', label: '我的竞赛', icon: 'trophy' },
]

function normalizeTab(raw: unknown): PanelKey {
  const hit = menus.find((m) => m.key === raw)
  return hit ? hit.key : 'submissions'
}

const activeKey = ref<PanelKey>(normalizeTab(route.query.tab))

function onSelectMenu(key: string) {
  const next = normalizeTab(key)
  activeKey.value = next
  router.replace({ path: '/space', query: { tab: next } })
}

watch(
  () => route.query.tab,
  (tab) => {
    activeKey.value = normalizeTab(tab)
  },
)

const activeMenu = computed(() => menus.find((m) => m.key === activeKey.value))
</script>

<template>
  <div class="space-page">
    <div class="space-shell">
      <aside class="space-sider">
        <div class="sider-title">用户空间</div>
        <div
          v-for="m in menus"
          :key="m.key"
          class="sider-item"
          :class="{ active: m.key === activeKey }"
          @click="onSelectMenu(m.key)"
        >
          <IconParkCode v-if="m.icon === 'code'" :size="16" />
          <IconParkBookOpen v-else-if="m.icon === 'book'" :size="16" />
          <IconParkTrophy v-else-if="m.icon === 'trophy'" :size="16" />
          <span class="sider-label">{{ m.label }}</span>
        </div>
      </aside>

      <div class="space-main">
        <SubmissionsPanel v-if="activeKey === 'submissions'" />
        <ProblemsPanel v-else-if="activeKey === 'problems'" />
        <ContestsPanel v-else-if="activeKey === 'contests'" />
        <AEmpty v-else :description="activeMenu?.label" />
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.space-page {
  display: flex;
  flex: 1;
  flex-direction: column;
  width: 100%;
  min-height: 0;
  background: #fff;
}

.space-shell {
  display: flex;
  flex: 1;
  width: 100%;
  min-height: 0;
}

.space-sider {
  width: 200px;
  flex-shrink: 0;
  padding: 20px 12px;
  border-right: 1px solid #f0f0f0;
  background: #fff;
  overflow-y: auto;
}

.sider-title {
  padding: 4px 10px 14px;
  font-size: 16px;
  font-weight: 600;
  color: rgba(0, 0, 0, 0.88);
}

.sider-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  cursor: pointer;
  border-radius: 6px;
  color: rgba(0, 0, 0, 0.88);
  font-size: 14px;
  user-select: none;

  &:hover {
    background: rgba(0, 0, 0, 0.04);
  }

  &.active {
    background: rgba(0, 0, 0, 0.06);
    font-weight: 500;
  }
}

.space-main {
  flex: 1;
  min-width: 0;
  min-height: 0;
  padding: 16px 20px 24px;
  background: #fff;
  overflow-x: hidden;
  overflow-y: auto;
}

@media (max-width: 640px) {
  .space-shell {
    flex-direction: column;
  }

  .space-sider {
    width: 100%;
    padding: 8px 12px;
    border-right: 0;
    border-bottom: 1px solid #f0f0f0;
    overflow-x: auto;
    overflow-y: hidden;
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .sider-title {
    display: none;
  }

  .sider-item {
    flex-shrink: 0;
    padding: 8px 12px;
    min-height: 36px;
  }

  .space-main {
    padding: 12px 16px 24px;
    overflow: visible;
  }
}
</style>
