import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('@/service/api', () => ({
  api: {
    login: vi.fn(async () => ({ token: 'tok-123', role: 'admin' })),
    profile: vi.fn(async () => ({ username: 'admin', role: 'admin' })),
    menus: vi.fn(async () => ({ menus: [{ path: '/b', title: 'B', order: 2 }, { path: '/a', title: 'A', order: 1 }] })),
  },
}))

import { useAuthStore } from '@/store/auth'

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
})

describe('auth store', () => {
  it('登录后保存 token、角色、按 order 排序菜单', async () => {
    const store = useAuthStore()
    await store.login('admin', 'pw')
    expect(store.token).toBe('tok-123')
    expect(store.role).toBe('admin')
    expect(localStorage.getItem('admin_token')).toBe('tok-123')
    expect(store.menus.map((m) => m.path)).toEqual(['/a', '/b'])
  })

  it('登出清空状态与本地 token', () => {
    const store = useAuthStore()
    store.token = 'x'
    localStorage.setItem('admin_token', 'x')
    store.logout()
    expect(store.token).toBe('')
    expect(store.menus).toEqual([])
    expect(localStorage.getItem('admin_token')).toBeNull()
  })
})
