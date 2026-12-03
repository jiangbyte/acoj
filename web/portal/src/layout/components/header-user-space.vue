<script setup lang="ts">
/**
 * 顶栏用户区：力扣式下拉——头像昵称 / 用户空间快捷网格 / 账号设置与退出。
 */
import { message } from 'antdv-next'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

import { profileAvatarUrl } from '@/api/profile'
import { useUserStore } from '@/stores/user'

const vueRouter = useRouter()
const userStore = useUserStore()
const open = ref(false)

const displayName = computed(
  () => userStore.userInfo?.nickname || userStore.userInfo?.username || '用户',
)
const avatarSrc = computed(() => {
  const u = userStore.userInfo
  if (!u?.id || !u.avatar) return ''
  return profileAvatarUrl(u.id, u.avatar)
})

const shortcuts = [
  { key: 'submissions', label: '我的提交', icon: 'code', tab: 'submissions' },
  { key: 'problems', label: '我的题目', icon: 'book', tab: 'problems' },
  { key: 'contests', label: '我的竞赛', icon: 'trophy', tab: 'contests' },
]

function close() {
  open.value = false
}

function goUserHome() {
  const id = userStore.userInfo?.id
  close()
  if (!id) return
  vueRouter.push(`/user/${id}`)
}

function goSpace(tab: string) {
  close()
  vueRouter.push({ path: '/space', query: { tab } })
}

function goSettings() {
  close()
  vueRouter.push('/profile')
}

async function onLogout() {
  close()
  await userStore.logout(true)
  message.success('已退出登录')
  await vueRouter.replace('/login')
}
</script>

<template>
  <ADropdown v-model:open="open" placement="bottomRight" :trigger="['click']">
    <button type="button" class="user-trigger" :title="displayName">
      <AAvatar :size="28" :src="avatarSrc || undefined" style="background: #1677ff">
        {{ displayName.slice(0, 1) }}
      </AAvatar>
      <span class="user-name">{{ displayName }}</span>
    </button>

    <template #popupRender>
      <div class="user-panel" @click.stop>
        <button type="button" class="panel-head" @click="goUserHome">
          <AAvatar
            :size="40"
            :src="avatarSrc || undefined"
            style="background: #1677ff; font-size: 18px"
          >
            {{ displayName.slice(0, 1) }}
          </AAvatar>
          <div class="panel-head-text">
            <div class="panel-name">{{ displayName }}</div>
            <div class="panel-hint">查看主页</div>
          </div>
        </button>

        <div class="panel-grid">
          <button
            v-for="s in shortcuts"
            :key="s.key"
            type="button"
            class="grid-item"
            @click="goSpace(s.tab)"
          >
            <IconParkCode v-if="s.icon === 'code'" :size="22" />
            <IconParkBookOpen v-else-if="s.icon === 'book'" :size="22" />
            <IconParkTrophy v-else-if="s.icon === 'trophy'" :size="22" />
            <span>{{ s.label }}</span>
          </button>
        </div>

        <div class="panel-list">
          <button type="button" class="list-item" @click="goSettings">
            <IconParkUser :size="16" />
            <span>账号设置</span>
          </button>
          <button type="button" class="list-item" @click="onLogout">
            <IconParkLogout :size="16" />
            <span>退出</span>
          </button>
        </div>
      </div>
    </template>
  </ADropdown>
</template>

<style scoped lang="less">
.user-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  padding: 4px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  min-height: 36px;
  flex-shrink: 0;

  &:hover {
    background: rgba(0, 0, 0, 0.04);
  }
}

.user-name {
  max-width: 110px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  color: rgba(0, 0, 0, 0.85);
}

.user-panel {
  width: 280px;
  padding: 12px;
  border-radius: 10px;
  background: #fff;
  box-shadow:
    0 6px 16px 0 rgba(0, 0, 0, 0.08),
    0 3px 6px -4px rgba(0, 0, 0, 0.12),
    0 9px 28px 8px rgba(0, 0, 0, 0.05);
}

.panel-head {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  margin: 0 0 12px;
  padding: 8px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  text-align: left;

  &:hover {
    background: rgba(0, 0, 0, 0.04);
  }
}

.panel-head-text {
  min-width: 0;
}

.panel-name {
  font-size: 15px;
  font-weight: 600;
  color: rgba(0, 0, 0, 0.88);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.panel-hint {
  margin-top: 2px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}

.panel-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  margin-bottom: 10px;
}

.grid-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 72px;
  margin: 0;
  padding: 10px 6px;
  border: 0;
  border-radius: 8px;
  background: #f5f5f5;
  cursor: pointer;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.75);

  &:hover {
    background: #ebebeb;
    color: var(--ant-color-primary, #1677ff);
  }
}

.panel-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-top: 6px;
  border-top: 1px solid rgba(0, 0, 0, 0.06);
}

.list-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  margin: 0;
  padding: 10px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  font-size: 14px;
  color: rgba(0, 0, 0, 0.85);
  text-align: left;

  &:hover {
    background: rgba(0, 0, 0, 0.04);
  }
}

@media (max-width: 640px) {
  .user-name {
    display: none;
  }

  .user-trigger {
    padding: 4px;
  }

  .user-panel {
    width: 260px;
  }
}
</style>
