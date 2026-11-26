import { request } from '@/utils/request'

export interface Page<T> { list: T[]; total: number }
export interface LoginResult { token: string; role: string }
export interface ProfileResult { username: string; role: string }
export interface MenuItem { path: string; title: string; icon?: string; order: number }
export interface MenusResult { menus: MenuItem[] }

export interface UserItem { id: number; username: string; mobile: string; status: number; coin: number }
export interface OrderItem { order_no: string; user_id: number; amount: number; coin: number; status: number }
export interface WithdrawItem { withdraw_no: string; user_id: number; amount: number; channel: string; status: number; created_at: string }
export interface GiftItem { id: number; gift_id: number; name: string; icon: string; price: number; type: number; status: number }
export interface RoomItem { room_id: number; title: string; cover: string; anchor_id: number; status: number; viewer_cnt: number }
export interface ConfigItem { id: number; config_key: string; config_value: string; remark: string }

export const readyz = () => request<{ status: string; checks: Record<string,string> }>({ url: '/readyz', method: 'get', baseURL: '' })

export const api = {
  login: (d: { username: string; password: string }) =>
    request<LoginResult>({ url: '/admin/login', method: 'post', data: d }),
  profile: () => request<ProfileResult>({ url: '/admin/profile', method: 'get' }),
  menus: () => request<MenusResult>({ url: '/admin/menus', method: 'get' }),

  users: (p: { page: number; size: number }) => request<Page<UserItem>>({ url: '/admin/users', method: 'get', params: p }),
  setUserStatus: (id: number, status: number) => request({ url: `/admin/users/${id}/status`, method: 'put', data: { status } }),

  orders: (p: { page: number; size: number }) => request<Page<OrderItem>>({ url: '/admin/orders', method: 'get', params: p }),

  withdraws: (p: { page: number; size: number; status?: number }) => request<Page<WithdrawItem>>({ url: '/admin/withdraws', method: 'get', params: p }),
  reviewWithdraw: (no: string, d: { approved: boolean; remark?: string }) =>
    request({ url: `/admin/withdraws/${no}/review`, method: 'put', data: d }),

  gifts: (p: { page: number; size: number }) => request<Page<GiftItem>>({ url: '/admin/gifts', method: 'get', params: p }),
  createGift: (d: { gift_id: number; name: string; icon?: string; price: number; type: number }) =>
    request({ url: '/admin/gifts', method: 'post', data: d }),
  setGiftStatus: (giftId: number, status: number) => request({ url: `/admin/gifts/${giftId}/status`, method: 'put', data: { status } }),

  rooms: (p: { page: number; size: number }) => request<Page<RoomItem>>({ url: '/admin/rooms', method: 'get', params: p }),
  closeRoom: (roomId: number) => request({ url: `/admin/rooms/${roomId}/close`, method: 'put' }),

  configs: (p: { page: number; size: number }) => request<Page<ConfigItem>>({ url: '/admin/configs', method: 'get', params: p }),
  setConfig: (key: string, d: { config_value: string; remark?: string }) =>
    request({ url: `/admin/configs/${key}`, method: 'put', data: d }),

  openRound: (d: { channel: string; round_no: string; result: string; odds?: number }) =>
    request({ url: '/admin/game/round/open', method: 'post', data: d }),

  auditLogs: (p: { page: number; size: number }) => request<AuditsResult>({ url: '/admin/audit-logs', method: 'get', params: p }),
}

export interface AuditItem { id: number; username: string; role: string; ip: string; method: string; path: string; status_code: number; created_at: string }
export interface AuditsResult { list: AuditItem[]; total: number }

