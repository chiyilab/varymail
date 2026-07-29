import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi } from '@/api/auth'
import { getToken, setToken } from '@/api/request'
import { userFromToken } from '@/utils/jwt'

/* 旧版本曾把用户信息存到 localStorage，启动时清理残留 */
localStorage.removeItem('vm_user_info')

export const useAuthStore = defineStore('auth', () => {
  /* 初始化时从 JWT 解码基本信息，刷新页面不丢登录态；完整资料由 fetchMe 补全 */
  const user = ref(userFromToken(getToken()))

  const isLoggedIn = computed(() => !!user.value && !!getToken())
  const isAdmin = computed(() => user.value?.role === 'admin')

  function setAuth(token, u) {
    setToken(token)
    user.value = u || userFromToken(token)
  }

  function clearAuth() {
    setToken('')
    user.value = null
  }

  async function register(data) {
    const res = await authApi.register(data)
    setAuth(res.data.token, res.data.user)
    return res.data.user
  }

  async function login(data) {
    const res = await authApi.login(data)
    setAuth(res.data.token, res.data.user)
    return res.data.user
  }

  async function logout() {
    try {
      await authApi.logout()
    } catch {
      /* 接口失败也照常清除本地登录态 */
    }
    clearAuth()
  }

  /* 启动时用本地 token 拉取最新用户信息；token 失效由拦截器统一清理 */
  async function fetchMe() {
    if (!getToken()) return
    try {
      const res = await authApi.me()
      user.value = res.data
    } catch {
      if (!getToken()) user.value = null
    }
  }

  return { user, isLoggedIn, isAdmin, register, login, logout, fetchMe, clearAuth }
})
