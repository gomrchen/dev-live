import { describe, it, expect, beforeEach, vi } from 'vitest'
import http, { request, ApiError } from '@/utils/request'

// 用自定义 adapter 注入统一响应体，验证拦截器行为
let canned: { data: unknown; status?: number; reject?: boolean }

beforeEach(() => {
  canned = { data: { code: 0, message: 'ok', data: { ok: true } } }
  localStorage.clear()
  location.hash = ''
  ;(http.defaults as any).adapter = async (config: any) => {
    if (canned.reject) {
      const e: any = new Error('Request failed')
      e.response = { status: canned.status ?? 500, data: canned.data, config }
      e.config = config
      throw e
    }
    return { data: canned.data, status: canned.status ?? 200, statusText: 'OK', headers: {}, config }
  }
})

describe('request interceptor', () => {
  it('code=0 解包返回 data', async () => {
    const r = await request<{ ok: boolean }>({ url: '/x' })
    expect(r).toEqual({ ok: true })
  })

  it('业务错误码抛出 ApiError', async () => {
    canned.data = { code: 2, message: '参数错误', data: null }
    await expect(request({ url: '/x' })).rejects.toBeInstanceOf(ApiError)
    await expect(request({ url: '/x' })).rejects.toMatchObject({ code: 2, message: '参数错误' })
  })

  it('403 使用统一无权限文案', async () => {
    canned.data = { code: 403, message: 'x', data: null }
    await expect(request({ url: '/x' })).rejects.toMatchObject({ code: 403, message: '没有执行该操作的权限' })
  })

  it('401 清除 token 并跳转登录', async () => {
    localStorage.setItem('admin_token', 't')
    canned.data = { code: 401, message: '未登录', data: null }
    await expect(request({ url: '/x' })).rejects.toBeInstanceOf(ApiError)
    expect(localStorage.getItem('admin_token')).toBeNull()
    expect(location.hash).toBe('#/login')
  })

  it('HTTP 401 同样清 token 跳登录', async () => {
    localStorage.setItem('admin_token', 't')
    canned = { data: { message: 'unauth' }, status: 401, reject: true }
    await expect(request({ url: '/x' })).rejects.toBeInstanceOf(ApiError)
    expect(localStorage.getItem('admin_token')).toBeNull()
    expect(location.hash).toBe('#/login')
  })
})
