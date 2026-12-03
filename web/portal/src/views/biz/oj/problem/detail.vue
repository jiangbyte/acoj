<script setup lang="ts">
/**
 * 练习提交页：拉题库详情，挂载可复用 SubmitWorkbench。
 */
import { message } from 'antdv-next'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getProblemDetail } from '@/api/biz/oj'
import SubmitWorkbench from '@/components/biz/oj/submit-workbench/index.vue'

defineOptions({ name: 'PortalProblemDetail' })

const route = useRoute()
const router = useRouter()
const id = computed(() => String(route.params.id || ''))
const loading = ref(false)
const problem = ref<any>(null)

async function load() {
  if (!id.value) return
  loading.value = true
  try {
    problem.value = await getProblemDetail(id.value)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '题目不存在或未发布')
    problem.value = null
  } finally {
    loading.value = false
  }
}

watch(id, () => {
  void load()
})

onMounted(load)
</script>

<template>
  <SubmitWorkbench
    :problem="problem"
    :loading="loading"
    :problem-id="id"
    allow-sample
    back-tooltip="返回题库"
    :login-redirect="`/problems/${id}`"
    @back="router.push('/problems')"
  />
</template>
