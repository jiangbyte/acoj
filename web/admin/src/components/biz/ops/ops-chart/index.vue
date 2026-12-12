<script setup lang="ts">
import { BarChart, GaugeChart, PieChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import VChart from 'vue-echarts'

use([
  CanvasRenderer,
  PieChart,
  GaugeChart,
  BarChart,
  GridComponent,
  LegendComponent,
  TooltipComponent,
])

withDefaults(
  defineProps<{
    option: Record<string, unknown>
    height?: string
  }>(),
  { height: '220px' },
)
</script>

<template>
  <div class="ops-chart" :style="{ height }">
    <VChart :option="option" autoresize />
  </div>
</template>

<style scoped>
.ops-chart {
  width: 100%;
  min-width: 0;
}
</style>
