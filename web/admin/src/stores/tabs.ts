import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export type TabItem = {
  path: string
  fullPath: string
  name: string
  title: string
  /** 菜单图标名，与 route.meta.icon / 侧栏 MenuIcon 一致 */
  icon?: string
  affix?: boolean
  /** 是否纳入 keep-alive，来自 route.meta.keepAlive */
  keepAlive?: boolean
}

/**
 * 多页签：affix 与动态分列存储，展示时 affix 始终在左。
 */
export const useTabsStore = defineStore('tabs', () => {
  const affixTabs = ref<TabItem[]>([])
  const dynamicTabs = ref<TabItem[]>([])
  const activePath = ref('')

  /** 对外合并列表：affix 在左，动态在右 */
  const tabs = computed(() => [...affixTabs.value, ...dynamicTabs.value])

  function findExisting(path: string): TabItem | undefined {
    return (
      affixTabs.value.find((t) => t.path === path) ||
      dynamicTabs.value.find((t) => t.path === path)
    )
  }

  function patchTab(exist: TabItem, tab: TabItem) {
    if (tab.title) exist.title = tab.title
    if (tab.fullPath) exist.fullPath = tab.fullPath
    if (tab.icon) exist.icon = tab.icon
    if (tab.keepAlive !== undefined) exist.keepAlive = tab.keepAlive
  }

  function setActive(path: string) {
    activePath.value = path
  }

  function openTab(tab: TabItem) {
    // 1. 已在固定区：只回写元数据，禁止挪到动态区
    const inAffix = affixTabs.value.find((t) => t.path === tab.path)
    if (inAffix) {
      patchTab(inAffix, tab)
      inAffix.affix = true
      activePath.value = tab.path
      return
    }
    // 2. 路由声明为固定，但从动态区打开过：提升到固定区
    const dynIdx = dynamicTabs.value.findIndex((t) => t.path === tab.path)
    if (tab.affix) {
      if (dynIdx >= 0) {
        const [moved] = dynamicTabs.value.splice(dynIdx, 1)
        patchTab(moved, tab)
        moved.affix = true
        affixTabs.value.push(moved)
      } else {
        affixTabs.value.push({ ...tab, affix: true })
      }
      activePath.value = tab.path
      return
    }
    // 3. 动态页：已存在则回写，否则追加
    if (dynIdx >= 0) {
      patchTab(dynamicTabs.value[dynIdx], tab)
      activePath.value = tab.path
      return
    }
    dynamicTabs.value.push({ ...tab, affix: false })
    activePath.value = tab.path
  }

  function closeTab(path: string) {
    // 1. 固定页签一律不关
    if (affixTabs.value.some((t) => t.path === path)) return
    // 2. 只从动态列表移除
    const idx = dynamicTabs.value.findIndex((t) => t.path === path)
    if (idx < 0) return
    dynamicTabs.value.splice(idx, 1)
    // 3. 关的是当前高亮时，优先同下标邻居 → 动态末项 → 固定末项
    if (activePath.value === path) {
      const next =
        dynamicTabs.value[idx] ||
        dynamicTabs.value[idx - 1] ||
        dynamicTabs.value[dynamicTabs.value.length - 1] ||
        affixTabs.value[affixTabs.value.length - 1]
      activePath.value = next?.path || ''
    }
  }

  function closeOthers(path: string) {
    // 保留全部固定页签；动态区只留指定 path（且该 path 本身不是固定）
    dynamicTabs.value = dynamicTabs.value.filter((t) => t.path === path)
    activePath.value = path
  }

  function closeAll() {
    // 只清动态，固定页签保留在左侧
    dynamicTabs.value = []
    activePath.value = affixTabs.value[0]?.path || ''
  }

  /** 清理缓存：只清动态页签，不动 affix */
  function reset() {
    dynamicTabs.value = []
    const stillActive = tabs.value.some((t) => t.path === activePath.value)
    if (!stillActive) {
      activePath.value = affixTabs.value[0]?.path || ''
    }
  }

  /** 登出：两边全部清空 */
  function resetAll() {
    affixTabs.value = []
    dynamicTabs.value = []
    activePath.value = ''
  }

  return {
    tabs,
    activePath,
    setActive,
    openTab,
    closeTab,
    closeOthers,
    closeAll,
    reset,
    resetAll,
  }
})
