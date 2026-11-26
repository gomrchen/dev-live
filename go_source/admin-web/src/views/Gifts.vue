<template>
  <div class="page">
    <div class="toolbar"><h2>礼物管理</h2>
      <n-button type="primary" size="small" @click="openCreate">新增礼物</n-button>
    </div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
    <n-modal v-model:show="modalOpen">
      <n-card title="新增礼物" style="width: 520px" :bordered="false" size="huge" role="dialog" aria-modal="true">
      <n-form :model="form">
        <n-form-item label="业务ID"> <n-input-number v-model:value="form.gift_id" /></n-form-item>
        <n-form-item label="名称"> <n-input v-model:value="form.name" /></n-form-item>
        <n-form-item label="图标URL"> <n-input v-model:value="form.icon" /></n-form-item>
        <n-form-item label="价格(分)"> <n-input-number v-model:value="form.price" /></n-form-item>
        <n-form-item label="类型"> <n-select v-model:value="form.type" :options="[{label:'普通',value:1},{label:'高级',value:2}]" /></n-form-item>
        <n-form-item label="状态"> <n-select v-model:value="form.status" :options="[{label:'上架',value:1},{label:'下架',value:2}]" /></n-form-item>
      </n-form>
      <template #footer>
        <div style="display:flex;justify-content:flex-end;gap:8px">
          <n-button @click="modalOpen = false">取消</n-button>
          <n-button type="primary" @click="submit">提交</n-button>
        </div>
      </template>
      </n-card>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NButton, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type GiftItem } from '@/service/api'

const rows = ref<GiftItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const modalOpen = ref(false)
const message = useMessage()

const form = ref({ gift_id: 0, name: '', icon: '', price: 0, type: 1 as number, status: 1 as number })

const columns: DataTableColumns<GiftItem> = [
  { title: '业务ID', key: 'gift_id' },
  { title: '名称', key: 'name' },
  { title: '价格(分)', key: 'price' },
  { title: '类型', key: 'type', render: (r) => h(NTag, {}, { default: () => r.type === 1 ? '普通' : '高级' }) },
  { title: '状态', key: 'status', render: (r) => h(NTag, { type: r.status === 1 ? 'success' : 'error' }, { default: () => r.status === 1 ? '上架' : '下架' }) },
  {
    title: '操作', key: 'actions',
    render: (r) => h(NButton, { size: 'small', type: r.status === 1 ? 'error' : 'primary', onClick: () => toggle(r) }, { default: () => (r.status === 1 ? '下架' : '上架') }),
  },
]

function openCreate() { form.value = { gift_id: 0, name: '', icon: '', price: 0, type: 1, status: 1 }; modalOpen.value = true }
async function submit() {
  try {
    await api.createGift(form.value)
    message.success('创建成功')
    modalOpen.value = false
    await load()
  } catch (e: any) { message.error(e?.message || '创建失败') }
}
async function load() {
  loading.value = true
  try {
    const data = await api.gifts({ page: page.value, size: size.value })
    rows.value = data.list
    total.value = data.total
  } catch (e: any) { message.error(e?.message || '加载失败') } finally { loading.value = false }
}
async function toggle(r: GiftItem) {
  try {
    await api.setGiftStatus(r.gift_id, r.status === 1 ? 2 : 1)
    message.success('已更新')
    await load()
  } catch (e: any) { message.error(e?.message || '更新失败') }
}
function onPage(p: number) { page.value = p; load() }
onMounted(load)
</script>
