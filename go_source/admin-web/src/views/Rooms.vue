<template>
  <div class="page">
    <div class="toolbar"><h2>直播间管理</h2></div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NButton, NPopconfirm, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type RoomItem } from '@/service/api'

const rows = ref<RoomItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const message = useMessage()

const statusText = (s: number) => (s === 1 ? '开播中' : s === 2 ? '已关播' : '未开播')
const statusType = (s: number) => (s === 1 ? 'success' : 'warning')

const columns: DataTableColumns<RoomItem> = [
  { title: '房间ID', key: 'room_id' },
  { title: '标题', key: 'title' },
  { title: '主播ID', key: 'anchor_id' },
  { title: '观众数', key: 'viewer_cnt' },
  { title: '状态', key: 'status', render: (r) => h(NTag, { type: statusType(r.status) as any }, { default: () => statusText(r.status) }) },
  {
    title: '操作', key: 'actions',
    render: (r) => (r.status === 1 ? h(NPopconfirm, { onPositiveClick: () => close(r.room_id) }, {
      trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => '强制关播' }),
      default: () => '确认关闭该直播间？',
    }) : '-'),
  },
]

async function load() {
  loading.value = true
  try {
    const data = await api.rooms({ page: page.value, size: size.value })
    rows.value = data.list
    total.value = data.total
  } catch (e: any) { message.error(e?.message || '加载失败') } finally { loading.value = false }
}
async function close(roomId: number) {
  try {
    await api.closeRoom(roomId)
    message.success('已关播')
    await load()
  } catch (e: any) { message.error(e?.message || '关播失败') }
}
function onPage(p: number) { page.value = p; load() }
onMounted(load)
</script>
