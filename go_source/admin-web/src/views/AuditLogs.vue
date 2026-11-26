<template>
  <div class="page">
    <div class="toolbar"><h2>操作审计日志</h2></div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
    <div class="caption">记录管理端 POST/PUT/DELETE 的操作（失败只记日志、不影响请求）。</div>
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type AuditItem } from '@/service/api'

const rows = ref<AuditItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const message = useMessage()

const statusType = (s: number) => (s >= 400 ? 'error' : 'warning')

const columns: DataTableColumns<AuditItem> = [
  { title: '时间', key: 'created_at' },
  { title: '用户', key: 'username' },
  { title: '角色', key: 'role' },
  { title: 'IP', key: 'ip' },
  { title: '方法', key: 'method' },
  { title: '路径', key: 'path' },
  { title: '状态码', key: 'status_code', render: (r) => h(NTag, { type: statusType(r.status_code) as any }, { default: () => String(r.status_code) }) },
]

async function load() {
  loading.value = true
  try {
    const data = await api.auditLogs({ page: page.value, size: size.value })
    rows.value = data.list
    total.value = data.total
  } catch (_e: any) { message.error(_e?.message || '加载失败') } finally { loading.value = false }
}
function onPage(p: number) { page.value = p; load() }
onMounted(load)
</script>
