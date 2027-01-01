import { onMounted, onUnmounted, reactive } from 'vue'

import { fetchPublicConfig } from '@/api/system/config'
import {
  DEFAULT_AUTH_PUBLIC_POLICY,
  parseAuthPublicPolicy,
  type AuthConfigItem,
  type AuthPublicPolicy,
} from '@/lib/auth/policy'
import {
  DEFAULT_STORAGE_PUBLIC_POLICY,
  parseStoragePublicPolicy,
  type StoragePublicPolicy,
} from '@/lib/file/policy'

const CHANNEL = 'acoj-public-config'

export function notifyPublicConfigChanged() {
  window.dispatchEvent(new Event(CHANNEL))
  try {
    const channel = new BroadcastChannel(CHANNEL)
    channel.postMessage('changed')
    channel.close()
  } catch {
    // 旧环境没有 BroadcastChannel 时只刷新当前页
  }
}

export function subscribePublicConfig(onChange: () => void) {
  const refresh = () => onChange()
  window.addEventListener(CHANNEL, refresh)
  window.addEventListener('focus', refresh)
  const onVisible = () => {
    if (document.visibilityState === 'visible') onChange()
  }
  document.addEventListener('visibilitychange', onVisible)
  let channel: BroadcastChannel | null = null
  try {
    channel = new BroadcastChannel(CHANNEL)
    channel.onmessage = refresh
  } catch {
    channel = null
  }
  return () => {
    window.removeEventListener(CHANNEL, refresh)
    window.removeEventListener('focus', refresh)
    document.removeEventListener('visibilitychange', onVisible)
    channel?.close()
  }
}

export async function loadPublicConfigItems(): Promise<AuthConfigItem[]> {
  const data = await fetchPublicConfig()
  return (data?.items ?? data?.Items ?? []) as AuthConfigItem[]
}

export function usePublicAuthPolicy() {
  const policy = reactive({ ...DEFAULT_AUTH_PUBLIC_POLICY }) as AuthPublicPolicy
  async function refresh() {
    try {
      Object.assign(policy, parseAuthPublicPolicy(await loadPublicConfigItems()))
    } catch {
      // 拉取失败沿用当前值
    }
  }
  onMounted(() => {
    void refresh()
    const stop = subscribePublicConfig(() => {
      void refresh()
    })
    onUnmounted(stop)
  })
  return { policy, refresh }
}

export function usePublicStoragePolicy() {
  const policy = reactive({ ...DEFAULT_STORAGE_PUBLIC_POLICY }) as StoragePublicPolicy
  async function refresh() {
    try {
      Object.assign(policy, parseStoragePublicPolicy(await loadPublicConfigItems()))
    } catch {
      // 拉取失败沿用当前值
    }
  }
  onMounted(() => {
    void refresh()
    const stop = subscribePublicConfig(() => {
      void refresh()
    })
    onUnmounted(stop)
  })
  return { policy, refresh }
}
