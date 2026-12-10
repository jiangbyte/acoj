<script setup lang="ts">
/**
 * OJ 标签管理：CRUD + 批量删除（有引用不可删）。
 */
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref } from 'vue'

import { createTag, deleteTag, pageTag, updateTag } from '@/api/biz/oj-tag'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'OjTag' })

const defaultQuery = { name: '' }
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const selectedKeys = ref<string[]>([])

const columns = withEllipsisColumns([
  { title: '名称', dataIndex: 'name', width: 220 },
  { title: '引用题目', dataIndex: 'ref_count', width: 100 },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 140, fixed: 'right' as const },
])

const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedKeys.value = keys.map(String)
  },
}))

async function loadData() {
  tableLoading.value = true
  try {
    const resp = await pageTag({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      name: queryForm.name || undefined,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
    selectedKeys.value = []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载标签失败')
  } finally {
    tableLoading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  loadData()
}

function onReset() {
  Object.assign(queryForm, defaultQuery)
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

const modalOpen = ref(false)
const modalSubmitting = ref(false)
const editingId = ref<string | null>(null)
const modalTitle = computed(() => (editingId.value ? '编辑标签' : '新建标签'))
const formRef = ref()
const formState = reactive({ name: '' })

function openCreate() {
  editingId.value = null
  formState.name = ''
  modalOpen.value = true
}

function openEdit(record: any) {
  editingId.value = record.id
  formState.name = record.name || ''
  modalOpen.value = true
}

async function submitForm() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  modalSubmitting.value = true
  try {
    if (editingId.value) {
      await updateTag({ id: editingId.value, name: formState.name })
      message.success('更新成功')
    } else {
      await createTag({ name: formState.name })
      message.success('创建成功')
    }
    modalOpen.value = false
    await loadData()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    modalSubmitting.value = false
  }
}

function confirmDelete(ids: string[]) {
  if (!ids.length) {
    message.warning('请先选择标签')
    return
  }
  const referenced = tableData.value.filter(
    (r) => ids.includes(String(r.id)) && Number(r.ref_count || 0) > 0,
  )
  Modal.confirm({
    title: '确认删除',
    content:
      referenced.length > 0
        ? `选中 ${ids.length} 个标签，其中 ${referenced.length} 个仍有题目引用将被跳过，是否继续删除其余项？`
        : `确定删除选中的 ${ids.length} 个标签？`,
    okType: 'danger',
    async onOk() {
      try {
        await deleteTag(ids)
        message.success('删除成功')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '删除失败')
        throw e
      }
    },
  })
}

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="名称">
        <AInput
          v-model:value="queryForm.name"
          placeholder="标签名称"
          allow-clear
          style="width: 200px"
        />
      </AFormItem>
    </PageSearch>

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading"
      :row-selection="rowSelection"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton v-privilege="'oj:tag:create'" type="primary" @click="openCreate">新建</AButton>
        <AButton
          v-privilege="'oj:tag:delete'"
          danger
          :disabled="!selectedKeys.length"
          @click="confirmDelete(selectedKeys)"
        >
          批量删除
        </AButton>
      </template>
      <template #toolbarRight>
        <AButton type="text" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'name'">
          <EllipsisText :text="record.name" />
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton v-privilege="'oj:tag:update'" type="link" size="small" @click="openEdit(record)">
            编辑
          </AButton>
          <AButton
            v-privilege="'oj:tag:delete'"
            type="link"
            size="small"
            danger
            @click="confirmDelete([record.id])"
          >
            删除
          </AButton>
        </template>
      </template>
    </PageTable>

    <AModal
      v-model:open="modalOpen"
      :title="modalTitle"
      :confirm-loading="modalSubmitting"
      destroy-on-hidden
      @ok="submitForm"
    >
      <AForm ref="formRef" :model="formState" layout="vertical">
        <AFormItem label="名称" name="name" :rules="[{ required: true, message: '请输入名称' }]">
          <AInput
            v-model:value="formState.name"
            :maxlength="64"
            show-count
            allow-clear
            placeholder="请输入名称"
          />
        </AFormItem>
      </AForm>
    </AModal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  gap: 10px;
}
</style>
