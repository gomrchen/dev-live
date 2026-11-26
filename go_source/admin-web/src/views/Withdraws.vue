<template>
  <div class="page">
    <div class="toolbar">
      <h2>提现审核</h2>
      <n-radio-group v-model:value="statusFilter" @update:value="onFilter">
        <n-radio-button :value="0">全部 / 待审核</n-radio-button>
        <n-radio-button :value="1">已通过</n-radio-button>
        <n-radio-button :value="2">已拒绝</n-radio-button>
      </n-radio-group>
    </div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NButton, NPopconfirm, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type WithdrawItem } from '@/service/api'

const rows = ref<WithdrawItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const statusFilter = ref(0)
const message = useMessage()

const statusText = (s: number) => (s === 1 ? '已通过' : s === 2 ? '已拒绝' : '待审核')
const statusType = (s: number) => (s === 1 ? 'success' : s === 2 ? 'error' : 'warning')

const columns: DataTableColumns<WithdrawItem> = [
  { title: '提现单号', key: 'withdraw_no' },
  { title: '用户ID', key: 'user_id', width: 90 },
  { title: '金额(分)', key: 'amount' },
  { title: '渠道', key: 'channel', width: 90 },
  { title: '状态', key: 'status', render: (r) => h(NTag, { type: statusType(r.status) as any }, { default: () => statusText(r.status) }) },
  { title: '时间', key: 'created_at' },
  {
    title: '操作', key: 'actions', width: 160,
    render: (r) => (r.status === 0 ? h('div', { style: 'display:flex;gap:8px' }, [
      h(NPopconfirm, { onPositiveClick: () => review(r, true) }, {
        trigger: () => h(NButton, { size: 'small', type: 'success' }, { default: () => '通过' }),
        default: () => '确认通过该提现？',
      }),
      h(NPopconfirm, { onPositiveClick: () => review(r, false) }, {
        trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => '拒绝' }),
        default: () => '确认拒绝并退回余额？',
      }),
    ]) : '-'),
  },
]

async function load() {
  loading.value = true
  try {
    const data = await api.withdraws({ page: page.value, size: size.value, status: statusFilter.value || undefined })
    rows.value = data.list
    total.value = data.total
  } catch (e: any) {
    message.error(e?.message || '加载失败')
  } finally { loading.value = false }
}
async function review(r: WithdrawItem, approved: boolean) {
  try {
    await api.reviewWithdraw(r.withdraw_no, { approved })
    message.success(approved ? '已通过' : '已拒绝并退款')
    await load()
  } catch (e: any) { message.error(e?.message || '操作失败') }
}
function onPage(p: number) { page.value = p; load() }
function onFilter() { page.value = 1; load() }
onMounted(load)
</script>
