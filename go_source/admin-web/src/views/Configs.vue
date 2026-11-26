<template>
  <div class="page">
    <div class="toolbar"><h2>系统参数</h2></div>
    <n-data-table :columns="columns" :data="rows" :loading="loading" :bordered="true" />
    <n-pagination style="margin-top: 16px" :page="page" :page-size="size" :item-count="total" @update:page="onPage" />
    <n-modal v-model:show="modalOpen">
      <n-card title="编辑参数" style="width: 520px" :bordered="false" size="huge" role="dialog" aria-modal="true">
      <n-form :model="form">
        <n-form-item label="Key"> <n-input v-model:value="key" readonly /></n-form-item>
        <n-form-item label="Value"> <n-input v-model:value="form.config_value" /></n-form-item>
        <n-form-item label="备注"> <n-input v-model:value="form.remark" /></n-form-item>
      </n-form>
      <template #footer>
        <div style="display:flex;justify-content:flex-end;gap:8px">
          <n-button @click="modalOpen = false">取消</n-button>
          <n-button type="primary" @click="save">保存</n-button>
        </div>
      </template>
      </n-card>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NButton, useMessage, type DataTableColumns } from 'naive-ui'
import { api, type ConfigItem } from '@/service/api'

const rows = ref<ConfigItem[]>([])
const page = ref(1)
const size = ref(20)
const total = ref(0)
const loading = ref(false)
const modalOpen = ref(false)
const key = ref('')
const form = ref({ config_value: '', remark: '' })
const message = useMessage()

const columns: DataTableColumns<ConfigItem> = [
  { title: '键名', key: 'config_key' },
  { title: '值', key: 'config_value' },
  { title: '备注', key: 'remark' },
  {
    title: '操作', key: 'actions',
    render: (r) => h(NButton, { size: 'small', type: 'primary', onClick: () => edit(r) }, { default: () => '编辑' }),
  },
]

async function load() {
  loading.value = true
  try {
    const data = await api.configs({ page: page.value, size: size.value })
    rows.value = data.list
    total.value = data.total
  } catch (e: any) { message.error(e?.message || '加载失败') } finally { loading.value = false }
}
function edit(r: ConfigItem) { key.value = r.config_key; form.value = { ...r }; modalOpen.value = true }
async function save() {
  try {
    await api.setConfig(key.value, form.value)
    message.success('已保存')
    modalOpen.value = false
    await load()
  } catch (e: any) { message.error(e?.message || '保存失败') }
}
function onPage(p: number) { page.value = p; load() }
onMounted(load)
</script>
