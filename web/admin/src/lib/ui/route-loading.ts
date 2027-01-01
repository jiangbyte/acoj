import type { Router } from 'vue-router'
import { ref } from 'vue'

/** 首次进入应用：覆盖空白首屏，直到第一次导航（含动态路由重进）完成。 */
export const appBooting = ref(true)
/** 布局内后续切页：短暂延迟后再显示，避免瞬时跳转闪一下。 */
export const routeLoading = ref(false)

const SHOW_DELAY_MS = 120
let delayTimer: ReturnType<typeof setTimeout> | undefined

function clearDelay() {
  if (delayTimer) {
    clearTimeout(delayTimer)
    delayTimer = undefined
  }
}

function finishRouteLoading() {
  clearDelay()
  routeLoading.value = false
}

export function setupRouteLoading(router: Router) {
  router.isReady().finally(() => {
    appBooting.value = false
  })
  router.beforeEach(() => {
    if (appBooting.value) return true
    clearDelay()
    delayTimer = setTimeout(() => {
      routeLoading.value = true
    }, SHOW_DELAY_MS)
    return true
  })
  router.afterEach(() => {
    finishRouteLoading()
  })
  router.onError(() => {
    finishRouteLoading()
    appBooting.value = false
  })
}
