<template>
  <div class="page">
    <div class="toolbar"><h2>订单管理</h2></div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type OrderItem } from '@/service/api'

const rows = ref<OrderItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const message = useMessage()

const statusText = (s: number) => (s === 1 ? '已支付' : s === 2 ? '已关闭' : '待支付')
const statusType = (s: number) => (s === 1 ? 'success' : s === 2 ? 'default' : 'warning')

const columns: DataTableColumns<OrderItem> = [
  { title: '订单号', key: 'order_no' },
  { title: '用户ID', key: 'user_id', width: 100 },
  { title: '金额(分)', key: 'amount' },
  { title: '到账币', key: 'coin' },
  { title: '状态', key: 'status', render: (r) => h(NTag, { type: statusType(r.status) as any }, { default: () => statusText(r.status) }) },
]

async function load() {
  loading.value = true
  try {
    const data = await api.orders({ page: page.value, size: size.value })
    rows.value = data.list
    total.value = data.total
  } catch (e: any) {
    message.error(e?.message || '加载失败')
  } finally { loading.value = false }
}
function onPage(p: number) { page.value = p; load() }
onMounted(load)
</script>
