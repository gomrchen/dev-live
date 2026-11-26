<template>
  <div class="page">
    <div class="toolbar"><h2>用户管理</h2></div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NButton, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type UserItem } from '@/service/api'

const rows = ref<UserItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const message = useMessage()

const columns: DataTableColumns<UserItem> = [
  { title: 'ID', key: 'id', width: 80 },
  { title: '用户名', key: 'username' },
  { title: '手机号', key: 'mobile' },
  { title: '余额(分)', key: 'coin' },
  {
    title: '状态', key: 'status',
    render: (r) => h(NTag, { type: r.status === 1 ? 'success' : 'error' }, { default: () => (r.status === 1 ? '正常' : '禁用') }),
  },
  {
    title: '操作', key: 'actions',
    render: (r) => h(NButton, {
      size: 'small',
      type: r.status === 1 ? 'error' : 'primary',
      onClick: () => toggle(r),
    }, { default: () => (r.status === 1 ? '封禁' : '解封') }),
  },
]

async function load() {
  loading.value = true
  try {
    const data = await api.users({ page: page.value, size: size.value })
    rows.value = data.list
    total.value = data.total
  } catch (e: any) {
    message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

async function toggle(r: UserItem) {
  const next = r.status === 1 ? 2 : 1
  try {
    await api.setUserStatus(r.id, next)
    message.success('已更新')
    await load()
  } catch (e: any) {
    message.error(e?.message || '更新失败')
  }
}

function onPage(p: number) { page.value = p; load() }
onMounted(load)
</script>
