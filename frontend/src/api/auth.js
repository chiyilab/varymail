import request from './request'

export const authApi = {
  // 发送邮箱验证码，scene: 'register' | 'reset'（同一邮箱同场景 120 秒冷却）
  sendCode(data) {
    return request.post('/auth/send-code', data)
  },

  // 注册（是否需要验证码由后台设置控制；第一个注册的账号自动成为管理员）
  register(data) {
    return request.post('/auth/register', data)
  },

  // 登录（旧登录会被挤下线）
  login(data) {
    return request.post('/auth/login', data)
  },

  // 找回密码：邮箱 + 验证码 + 新密码
  resetPassword(data) {
    return request.post('/auth/reset-password', data)
  },

  // 退出登录
  logout() {
    return request.post('/auth/logout')
  },

  // 获取当前登录用户
  me() {
    return request.get('/auth/me')
  },

  // 修改密码（成功后其它登录全部下线，返回当前会话的新 token）
  changePassword(data) {
    return request.put('/me/password', data)
  },

  // 获取 API Key（首次访问自动生成）
  getApiKey() {
    return request.get('/me/apikey')
  },

  // 重新生成 API Key，旧 Key 立即失效
  regenApiKey() {
    return request.post('/me/apikey')
  },
}
