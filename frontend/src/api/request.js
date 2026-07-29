import axios from 'axios'

const TOKEN_KEY = 'vm_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

const request = axios.create({
  baseURL: '/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor
request.interceptors.request.use(
  (config) => {
    const token = getToken()
    if (token) config.headers.Authorization = `Bearer ${token}`
    return config
  },
  (error) => Promise.reject(error)
)

// Response interceptor
request.interceptors.response.use(
  (response) => {
    // JWT 签发超过 2 小时后端自动续签，新 token 通过 X-New-Token 响应头返回
    const newToken = response.headers['x-new-token']
    if (newToken) setToken(newToken)
    return response.data
  },
  (error) => {
    const msg = error.response?.data?.message || error.message || 'Request failed'
    if (error.response?.status === 401 && getToken()) {
      // 登录过期或被挤下线：清除本地凭证，通知全局（LandingLayout 监听后弹登录框）。
      // 返回永不 settle 的 Promise 吞掉本次请求，避免各页面 catch 再弹一次错误提示
      setToken('')
      window.dispatchEvent(new CustomEvent('vm-auth-expired', { detail: msg }))
      console.error('[API Error]', msg)
      return new Promise(() => {})
    }
    console.error('[API Error]', msg)
    return Promise.reject(error)
  }
)

export default request
