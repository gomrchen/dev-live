import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/service/api'

export interface MenuItem { path: string; title: string; icon?: string; order: number }

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('admin_token') || '')
  const username = ref<string>('')
  const role = ref<string>('')
  const menus = ref<MenuItem[]>([])

  async function login(user: string, pass: string) {
    const data = await api.login({ username: user, password: pass })
    token.value = data.token
    role.value = data.role
    localStorage.setItem('admin_token', data.token)
    await loadProfile()
    await loadMenus()
  }

  async function loadProfile() {
    const p = await api.profile()
    username.value = p.username
    role.value = p.role
  }

  async function loadMenus() {
    const m = await api.menus()
    menus.value = [...m.menus].sort((a, b) => a.order - b.order)
  }

  function logout() {
    token.value = ''
    username.value = ''
    role.value = ''
    menus.value = []
    localStorage.removeItem('admin_token')
  }

  return { token, username, role, menus, login, loadProfile, loadMenus, logout }
})
