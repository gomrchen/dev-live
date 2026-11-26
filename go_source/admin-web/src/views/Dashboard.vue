<template>
  <div class="page">
    <h2>仪表盘</h2>
<n-tag :type="readyStatus.status==='ok'?'success':'error'" size="small">{{ readyStatus.status==='ok' ? '系统就绪' : '系统未就绪' }}</n-tag>
    <n-grid :cols="4" :x-gap="12">
      <n-gi><n-card title="用户总数">{{ stats.users }}</n-card></n-gi>
      <n-gi><n-card title="订单总数">{{ stats.orders }}</n-card></n-gi>
      <n-gi><n-card title="待审核提现">{{ stats.withdraws }}</n-card></n-gi>
      <n-gi><n-card title="礼物数">{{ stats.gifts }}</n-card></n-gi>
    </n-grid>
    <n-card style="margin-top: 16px" title="系统状态">
<p>{{ readyStatus.status }} · DB: {{ readyStatus.checks.database }} · Redis: {{ readyStatus.checks.redis }}</p>
</n-card>
<n-card style="margin-top: 16px" title="说明">
      <p>通过 <code>/api/v1/admin/menus</code> 动态菜单驱动左侧导航；各页面数据来自对应管理接口。</p>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive } from 'vue'
import { api, readyz } from '@/service/api'

const stats = reactive({ users: 0, orders: 0, withdraws: 0, gifts: 0 })
const readyStatus = reactive({ status: 'checking', checks: {} as Record<string, string> })

onMounted(async () => {
  try {
    const rs = await readyz()
    readyStatus.status = rs.status
    readyStatus.checks = rs.checks
  } catch (_e) {}

  const [u, o, w, g] = await Promise.allSettled([
    api.users({ page: 1, size: 1 }),
    api.orders({ page: 1, size: 1 }),
    api.withdraws({ page: 1, size: 1, status: 0 }),
    api.gifts({ page: 1, size: 1 }),
  ])
  if (u.status === 'fulfilled') stats.users = u.value.total
  if (o.status === 'fulfilled') stats.orders = o.value.total
  if (w.status === 'fulfilled') stats.withdraws = w.value.total
  if (g.status === 'fulfilled') stats.gifts = g.value.total
})
</script>
