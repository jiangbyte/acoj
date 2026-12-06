import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { mixWithWhite } from '@/lib/ui/color'
import { useAppConfigStore } from '@/stores/app-config'
import { useTabsStore } from '@/stores/tabs'

/** 页签公共逻辑：同步路由、切换/关闭、主题色变量。 */
export function usePageTag() {
  const route = useRoute()
  const router = useRouter()
  const tabsStore = useTabsStore()
  const appConfig = useAppConfigStore()

  const pageTagFlag = computed(() => appConfig.state.pageTagFlag)
  const primary = computed(() => appConfig.state.themeColor)
  const primaryBg = computed(() => mixWithWhite(appConfig.state.themeColor, 0.88))
  const borderRadius = computed(() => `${appConfig.state.borderRadius}px`)

  /** 关闭中的 path：避免关页后路由瞬时仍指向旧页时被 watch 再次 openTab */
  let closingPath = ''

  watch(
    () => route.fullPath,
    () => {
      if (!route.name || route.meta.public) return
      // 正在关闭当前路由对应页签时，禁止立刻加回
      if (closingPath && route.path === closingPath) return
      tabsStore.openTab({
        path: route.path,
        fullPath: route.fullPath,
        name: String(route.name),
        title: String(route.meta.title || route.name),
        icon: route.meta.icon ? String(route.meta.icon) : undefined,
        affix: Boolean(route.meta.affix),
        keepAlive: Boolean(route.meta.keepAlive),
      })
    },
    { immediate: true },
  )

  /** 只读绑定，避免 ATabs 删 tab 时 v-model setter 误导航 */
  const activeKey = computed(() => tabsStore.activePath || route.path)

  function selectTab(path: string | number) {
    const key = String(path)
    const tab = tabsStore.tabs.find((t) => t.path === key)
    const target = tab?.fullPath || key
    // 已在目标路由：只同步高亮，禁止无意义 push（否则关页后会早退导致路由停在已关页）
    if (route.path === key || route.fullPath === target) {
      tabsStore.setActive(key)
      return
    }
    tabsStore.setActive(key)
    void router.push(target)
  }

  function closeTab(path: string, e?: Event) {
    e?.stopPropagation()
    e?.preventDefault()
    const tab = tabsStore.tabs.find((t) => t.path === path)
    // 固定页签不可关
    if (!tab || tab.affix) return

    const closingCurrentRoute = route.path === path
    closingPath = path
    tabsStore.closeTab(path)

    const go = async () => {
      try {
        if (closingCurrentRoute && tabsStore.activePath) {
          const next = tabsStore.tabs.find((t) => t.path === tabsStore.activePath)
          await router.push(next?.fullPath || tabsStore.activePath)
        }
      } finally {
        if (closingPath === path) closingPath = ''
      }
    }
    void go()
  }

  function closeByMenu(closeAll: boolean) {
    const current = tabsStore.activePath
    if (closeAll || !current) {
      tabsStore.closeAll()
      if (tabsStore.activePath) selectTab(tabsStore.activePath)
      else void router.push('/home')
      return
    }
    tabsStore.closeOthers(current)
    selectTab(current)
  }

  function onContext(key: string, path?: string) {
    const target = path || tabsStore.activePath
    if (!target) return
    if (key === 'close') closeTab(target)
    if (key === 'others') {
      tabsStore.closeOthers(target)
      selectTab(target)
    }
    if (key === 'all') closeByMenu(true)
  }

  const operateMenu = {
    items: [
      { key: 'others', label: '关闭其他' },
      { key: 'all', label: '关闭全部' },
    ],
    onClick: (info: { key: string | number }) => onContext(String(info.key)),
  }

  return {
    pageTagFlag,
    tabsStore,
    activeKey,
    primary,
    primaryBg,
    borderRadius,
    selectTab,
    closeTab,
    closeByMenu,
    onContext,
    operateMenu,
  }
}
