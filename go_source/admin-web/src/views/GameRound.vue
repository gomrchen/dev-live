<template>
  <div class="page">
    <div class="toolbar"><h2>游戏开奖与结算</h2></div>
    <n-form :model="form">
      <n-form-item label="渠道"> <n-select v-model:value="form.channel" :options="['ag','sa','og','pt']" /></n-form-item>
      <n-form-item label="期号"> <n-input v-model:value="form.round_no" /></n-form-item>
      <n-form-item label="开奖结果"> <n-input v-model:value="form.result" /></n-form-item>
      <n-form-item label="赔率"> <n-input-number v-model:value="form.odds" :min="0" :step="10" /></n-form-item>
      <n-form-item>
        <n-button type="primary" :loading="opening" @click="submit">开奖并结算</n-button>
      </n-form-item>
    </n-form>
    <n-card style="margin-top: 16px" title="说明">开奖后按渠道/期号结算：命中 bet_type 与 result 的订单，按 赔付=下注×赔率/100 退款并写入中奖流水，其余标记为未中奖。</n-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { NButton, useMessage } from 'naive-ui'
import { api } from '@/service/api'

const form = ref({ channel: 'ag', round_no: '', result: '', odds: 200 })
const opening = ref(false)
const message = useMessage()

async function submit() {
  if (!form.value.round_no || !form.value.result) { message.warning('期号和结果均不能为空'); return }
  opening.value = true
  try {
    await api.openRound(form.value)
    message.success('开奖完成：' + form.value.round_no)
  } catch (_e: any) { message.error(_e.message || '开奖失败') } finally { opening.value = false }
}
</script>
