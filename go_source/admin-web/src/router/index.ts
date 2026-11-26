import { createRouter, createWebHashHistory, type RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: () => import('@/views/Login.vue'), meta: { public: true } },
  {
    path: '/',
    component: () => import('@/layout/index.vue'),
    redirect: '/dashboard',
    children: [
      { path: 'dashboard', name: 'dashboard', component: () => import('@/views/Dashboard.vue'), meta: { title: '仪表盘' } },
      { path: 'users', name: 'users', component: () => import('@/views/Users.vue'), meta: { title: '用户管理' } },
      { path: 'orders', name: 'orders', component: () => import('@/views/Orders.vue'), meta: { title: '订单管理' } },
      { path: 'withdraws', name: 'withdraws', component: () => import('@/views/Withdraws.vue'), meta: { title: '提现审核' } },
      { path: 'gifts', name: 'gifts', component: () => import('@/views/Gifts.vue'), meta: { title: '礼物管理' } },
      { path: 'rooms', name: 'rooms', component: () => import('@/views/Rooms.vue'), meta: { title: '直播间管理' } },
      { path: 'configs', name: 'configs', component: () => import('@/views/Configs.vue'), meta: { title: '系统参数' } },
      { path: 'game-round', name: 'game-round', component: () => import('@/views/GameRound.vue'), meta: { title: '游戏开奖' } },
      { path: 'audit-logs', name: 'audit-logs', component: () => import('@/views/AuditLogs.vue'), meta: { title: '操作审计' } },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
]

const router = createRouter({ history: createWebHashHistory(), routes })

router.beforeEach((to) => {
  if (to.meta.public) return true
  const token = localStorage.getItem('admin_token')
  if (!token) return { path: '/login', query: { redirect: to.fullPath } }
  return true
})

export default router
