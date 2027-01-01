<script setup lang="ts">
/**
 * 站点级页面加载：刷新首屏、路由切换、布局内容区等待共用。
 */
withDefaults(
  defineProps<{
    tip?: string
    fullscreen?: boolean
  }>(),
  {
    tip: '加载中…',
    fullscreen: false,
  },
)
</script>

<template>
  <div
    class="page-loading-host"
    :class="{
      'is-fullscreen': fullscreen,
      'is-overlay': !fullscreen,
    }"
    role="status"
    aria-live="polite"
    :aria-label="tip"
  >
    <div class="page-loading">
      <ASpin size="large" />
      <p class="page-loading-tip">{{ tip }}</p>
    </div>
  </div>
</template>

<style scoped>
.page-loading-host {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  width: 100%;
}

.page-loading-host.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 2000;
  min-height: 100%;
  background: #fff;
}

.page-loading-host.is-overlay {
  position: fixed;
  top: calc(56px + env(safe-area-inset-top, 0px));
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 15;
}

.page-loading {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  min-height: 0;
  color: #64748b;
  background: rgb(241 245 249 / 90%);
}

.page-loading-host.is-fullscreen .page-loading {
  background: #fff;
}

.page-loading-tip {
  margin: 0;
  font-size: 14px;
  line-height: 1.4;
}
</style>
