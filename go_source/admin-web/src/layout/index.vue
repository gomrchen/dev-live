<template>
  <n-layout style="height: 100vh">
    <n-layout-header bordered class="hd">
      <div class="brand">LiveOps 运营后台</div>
      <div class="right">
        <span class="who">{{ auth.username }} · {{ auth.role }}</span>
        <n-button size="small" quaternary @click="onLogout">退出</n-button>
      </div>
    </n-layout-header>
    <n-layout has-sider style="height: calc(100vh - 56px)">
      <n-layout-sider bordered :width="220" content-style="padding: 8px">
        <n-menu :value="activeKey" :options="menuOptions" @update:value="onSelect" />
      </n-layout-sider>
      <n-layout-content content-style="padding: 0">
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup lang="ts">
import { computed, h, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NMenu, type MenuOption } from 'naive-ui'
import { useAuthStore } from '@/store/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const activeKey = computed(() => route.path)

const menuOptions = computed<MenuOption[]>(() =>
  auth.menus.map((m) => ({
    key: m.path,
    label: () => h('span', null, m.title),
  })),
)

function onSelect(key: string) {
  if (key !== route.path) router.push(key)
}

function onLogout() {
  auth.logout()
  router.replace('/login')
}

onMounted(async () => {
  if (!auth.username) {
    try {
      await auth.loadProfile()
    } catch (_e) { /* token 失效由拦截器跳转 */ }
  }
  if (auth.menus.length === 0) {
    try { await auth.loadMenus() } catch (_e) { /* ignore */ }
  }
})
</script>

<style scoped>
.hd { height: 56px; display: flex; align-items: center; justify-content: space-between; padding: 0 20px; }
.brand { font-weight: 700; font-size: 16px; }
.right { display: flex; align-items: center; gap: 12px; }
.who { opacity: 0.7; font-size: 13px; }
</style>
