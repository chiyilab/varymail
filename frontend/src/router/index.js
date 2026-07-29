import { createRouter, createWebHistory } from 'vue-router'
import { getToken, setToken } from '@/api/request'
import { userFromToken } from '@/utils/jwt'
import message from '@/utils/message'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/Home.vue'),
    meta: { title: '首页', layout: 'landing' },
  },
  {
    path: '/mail',
    name: 'Mail',
    component: () => import('@/views/Mail.vue'),
    meta: { title: '邮箱', layout: 'landing', requiresAuth: true },
  },
  {
    path: '/settings',
    name: 'Settings',
    component: () => import('@/views/Settings.vue'),
    meta: { title: '用户设置', layout: 'landing', requiresAuth: true },
  },
  {
    path: '/recharge',
    name: 'Recharge',
    component: () => import('@/views/Recharge.vue'),
    meta: { title: '在线充值', layout: 'landing', requiresAuth: true },
  },
  {
    path: '/orders',
    name: 'Orders',
    component: () => import('@/views/Orders.vue'),
    meta: { title: '订单管理', layout: 'landing', requiresAuth: true },
  },
  { path: '/buy', redirect: '/mail' },
  { path: '/mailboxes', redirect: '/mail' },
  {
    path: '/api-docs',
    name: 'ApiDocs',
    component: () => import('@/views/ApiDocs.vue'),
    meta: { title: 'API 文档', layout: 'landing' },
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { title: 'Dashboard', layout: 'admin' },
  },
  {
    path: '/admin/services',
    name: 'AdminServices',
    component: () => import('@/views/AdminServices.vue'),
    meta: { title: '服务管理', layout: 'admin' },
  },
  {
    path: '/admin/mailboxes',
    name: 'AdminMailboxes',
    component: () => import('@/views/AdminMailboxes.vue'),
    meta: { title: '邮箱管理', layout: 'admin' },
  },
  {
    path: '/admin/orders',
    name: 'AdminOrders',
    component: () => import('@/views/AdminOrders.vue'),
    meta: { title: '订单管理', layout: 'admin' },
  },
  {
    path: '/admin/purchases',
    name: 'AdminPurchases',
    component: () => import('@/views/AdminPurchases.vue'),
    meta: { title: '购买管理', layout: 'admin' },
  },
  {
    path: '/admin/settings',
    name: 'AdminSettings',
    component: () => import('@/views/AdminSettings.vue'),
    meta: { title: '系统设置', layout: 'admin' },
  },
  {
    path: '/users',
    name: 'Users',
    component: () => import('@/views/Users.vue'),
    meta: { title: '用户管理', layout: 'admin' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

router.beforeEach((to, from) => {
  document.title = `${to.meta.title || 'Home'} — VarYMail`
  /* token 无效或已过期视同未登录，只弹登录框，不再叠加“无权访问”提示 */
  const user = userFromToken(getToken())
  if ((to.meta.requiresAuth || to.meta.layout === 'admin') && !user) {
    if (getToken()) setToken('') // 清掉过期 token，避免后续请求再触发 401 重复弹窗
    window.dispatchEvent(new CustomEvent('vm-require-login', { detail: { redirect: to.fullPath } }))
    return from.name ? false : '/'
  }
  /* 后台页面仅管理员可进 */
  if (to.meta.layout === 'admin' && user.role !== 'admin') {
    message.warning('无权访问，仅管理员可进入后台管理')
    return from.name ? false : '/'
  }
})

export default router
