<template>
  <n-config-provider :theme-overrides="themeOverrides">
    <component :is="layout">
      <router-view />
    </component>
  </n-config-provider>
</template>

<script setup>
import { computed, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NConfigProvider } from 'naive-ui'
import LandingLayout from '@/layouts/LandingLayout.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const layout = computed(() =>
  route.meta.layout === 'admin' ? AdminLayout : LandingLayout
)

/* 登录过期 / 账号被挤下线：全局统一处理。
   先留标记再跳回首页：首页布局已挂载时经 vm-open-login 立即弹登录框（顺带消费标记），
   未挂载（后台布局/首屏加载中）则由其挂载时读取标记弹出。
   监听在 setup 阶段注册——401 可能在应用初始化早期到达，晚于它注册会漏掉事件。 */
function onAuthExpired(e) {
  auth.clearAuth()
  const msg = e.detail || '登录已过期，请重新登录'
  sessionStorage.setItem('vm_relogin_msg', msg)
  // 无条件跳首页：事件可能在路由解析途中到达（此时 route 还是旧值），
  // 这里的 push 会取消进行中的导航，确保最终落在首页
  router.push('/').catch(() => {})
  window.dispatchEvent(new CustomEvent('vm-open-login', { detail: msg }))
}
window.addEventListener('vm-auth-expired', onAuthExpired)
onUnmounted(() => window.removeEventListener('vm-auth-expired', onAuthExpired))

/* naive-ui 主题对齐站点设计变量（--terra 宝蓝 / DM Sans） */
const themeOverrides = {
  common: {
    primaryColor: '#2b50e0',
    primaryColorHover: '#3d63e8',
    primaryColorPressed: '#1e3cc0',
    primaryColorSuppl: '#2b50e0',
    borderRadius: '8px',
    borderRadiusSmall: '6px',
    fontFamily: "'DM Sans', -apple-system, 'PingFang SC', 'Microsoft YaHei', sans-serif",
  },
  Switch: {
    railColorActive: '#2b50e0',
  },
  Button: {
    textColorPrimary: '#ffffff',
    textColorHoverPrimary: '#ffffff',
    textColorPressedPrimary: '#ffffff',
    textColorFocusPrimary: '#ffffff',
  },
}
</script>
