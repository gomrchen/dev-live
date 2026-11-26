import axios, { type AxiosRequestConfig } from 'axios'

// 统一响应体（后端）：{ code, message, data }，code===0 为成功
export interface ApiEnvelope<T = unknown> {
  code: number
  message: string
  data: T
}

export class ApiError extends Error {
  code: number
  constructor(code: number, message: string) {
    super(message)
    this.code = code
  }
}

const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || '/api/v1',
  timeout: 15000,
})

http.interceptors.request.use((cfg) => {
  const token = localStorage.getItem('admin_token')
  if (token) cfg.headers.Authorization = `Bearer ${token}`
  return cfg
})

http.interceptors.response.use(
  (res) => {
    const env = res.data as ApiEnvelope
    if (env && typeof env.code === 'number') {
      if (env.code === 0) return env.data
      if (env.code === 401 || env.code === 7001) {
        localStorage.removeItem('admin_token')
        if (location.hash !== '#/login') location.hash = '#/login'
      }
      if (env.code === 403) {
        throw new ApiError(env.code, '没有执行该操作的权限')
      }
      throw new ApiError(env.code, env.message || '请求失败')
    }
    return res.data
  },
  (err) => {
    const status = err?.response?.status
    const msg = err?.response?.data?.message || err.message || '网络错误'
    if (status === 401) {
      localStorage.removeItem('admin_token')
      if (location.hash !== '#/login') location.hash = '#/login'
    }
    return Promise.reject(new ApiError(status || -1, msg))
  },
)

export function request<T = unknown>(config: AxiosRequestConfig): Promise<T> {
  return http.request<unknown, T>(config)
}

export default http
