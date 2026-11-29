<script setup lang="ts">
import { theme } from 'antdv-next'
import zhCN from 'antdv-next/locale/zh_CN'
</script>

<template>
  <AConfigProvider
    :locale="zhCN"
    :theme="{
      algorithm: theme.defaultAlgorithm,
      token: { colorPrimary: '#1677ff', borderRadius: 6 },
    }"
  >
    <router-view />
  </AConfigProvider>
</template>
