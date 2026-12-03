<script setup lang="ts">
/**
 * 账号设置：资料 / 改密 / 邮箱 / 消息与日志占位；OJ「我的*」已迁至 /space。
 * 全高纯白 + 左右分割线，对齐力扣设置页观感。
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { useUserStore } from '@/stores/user'

import EmailPanel from './panels/email-panel.vue'
import PasswordPanel from './panels/password-panel.vue'
import PlaceholderPanel from './panels/placeholder-panel.vue'
import ProfilePanel from './panels/profile-panel.vue'

defineOptions({ name: 'PortalProfile' })

type PanelKey = 'profile' | 'password' | 'email' | 'message' | 'notice' | 'login-log' | 'oper-log'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const menus: { key: PanelKey; label: string; icon: string }[] = [
  { key: 'profile', label: '基本资料', icon: 'user' },
  { key: 'password', label: '修改密码', icon: 'lock' },
  { key: 'email', label: '绑定邮箱', icon: 'mail' },
  { key: 'message', label: '我的消息', icon: 'mail' },
  { key: 'notice', label: '通知公告', icon: 'volume-notice' },
  { key: 'login-log', label: '登录日志', icon: 'log' },
  { key: 'oper-log', label: '操作日志', icon: 'history' },
]

/** 合法面板 key；非法值回退基本资料 */
function normalizeTab(raw: unknown): PanelKey {
  const hit = menus.find((m) => m.key === raw)
  return hit ? hit.key : 'profile'
}

const activeKey = ref<PanelKey>(normalizeTab(route.query.tab))

function onSelectMenu(key: string) {
  const next = normalizeTab(key)
  activeKey.value = next
  router.replace({ path: '/profile', query: next === 'profile' ? {} : { tab: next } })
}

watch(
  () => route.query.tab,
  (tab) => {
    if (tab != null) activeKey.value = normalizeTab(tab)
  },
)

watch(
  () => userStore.mustChangePassword,
  (must) => {
    if (must) activeKey.value = 'password'
  },
  { immediate: true },
)

const tip = computed(() =>
  userStore.mustChangePassword ? '首次登录或密码已过期，请先修改密码' : '',
)

const activeMenu = computed(() => menus.find((m) => m.key === activeKey.value))
</script>

<template>
  <div class="profile-page">
    <AAlert v-if="tip" type="warning" show-icon :message="tip" class="tip" />

    <div class="profile-shell">
      <aside class="profile-sider">
        <div class="sider-title">账号设置</div>
        <div
          v-for="m in menus"
          :key="m.key"
          class="sider-item"
          :class="{ active: m.key === activeKey }"
          @click="onSelectMenu(m.key)"
        >
          <IconParkUser v-if="m.icon === 'user'" :size="16" />
          <IconParkLock v-else-if="m.icon === 'lock'" :size="16" />
          <IconParkMail v-else-if="m.icon === 'mail'" :size="16" />
          <IconParkVolumeNotice v-else-if="m.icon === 'volume-notice'" :size="16" />
          <IconParkLog v-else-if="m.icon === 'log'" :size="16" />
          <IconParkHistory v-else-if="m.icon === 'history'" :size="16" />
          <span class="sider-label">{{ m.label }}</span>
        </div>
      </aside>

      <div class="profile-main">
        <template v-if="activeKey === 'profile'">
          <ProfilePanel />
        </template>
        <template v-else-if="activeKey === 'password'">
          <PasswordPanel />
        </template>
        <template v-else-if="activeKey === 'email'">
          <EmailPanel />
        </template>
        <PlaceholderPanel
          v-else-if="activeKey === 'message'"
          title="我的消息"
          description="消息中心暂未接入"
        />
        <PlaceholderPanel
          v-else-if="activeKey === 'notice'"
          title="通知公告"
          description="通知公告暂未接入"
        />
        <PlaceholderPanel
          v-else-if="activeKey === 'login-log'"
          title="登录日志"
          description="登录日志暂未接入"
        />
        <PlaceholderPanel
          v-else-if="activeKey === 'oper-log'"
          title="操作日志"
          description="操作日志暂未接入"
        />
        <AEmpty v-else :description="activeMenu?.label" />
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.profile-page {
  display: flex;
  flex: 1;
  flex-direction: column;
  width: 100%;
  min-height: 0;
  background: #fff;
}

.tip {
  flex-shrink: 0;
  margin: 12px 16px 0;
}

.profile-shell {
  display: flex;
  flex: 1;
  width: 100%;
  min-height: 0;
}

.profile-sider {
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

.profile-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  padding: 16px 20px 24px;
  background: #fff;
  overflow: hidden;
}

@media (max-width: 640px) {
  .profile-shell {
    flex-direction: column;
  }

  .profile-sider {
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

  .profile-main {
    padding: 12px 16px 24px;
    overflow: visible;
  }
}
</style>
