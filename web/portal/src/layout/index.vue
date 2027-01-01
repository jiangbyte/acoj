<script setup lang="ts">
import { routeLoading } from '@/lib/ui/route-loading'

import LayoutFooter from './components/layout-footer.vue'
import LayoutHeader from './components/layout-header.vue'
</script>

<template>
  <div class="portal-layout">
    <LayoutHeader />

    <main class="portal-main">
      <div class="portal-main-inner">
        <router-view />
        <PageLoading v-if="routeLoading" />
      </div>
    </main>

    <LayoutFooter />
  </div>
</template>

<style scoped lang="less">
.portal-layout {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  min-height: 100dvh;
  width: 100%;
  max-width: 100%;
  overflow-x: clip;
  background: #fff;
}

.portal-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  -webkit-overflow-scrolling: touch;
}

.portal-main-inner {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  width: 100%;
}
</style>
