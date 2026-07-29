import request from './request'

export const settingApi = {
  // 公开站点配置（前台，无需登录，不含敏感项）
  getSiteConfig() {
    return request.get('/site-config')
  },

  // 完整系统设置（仅管理员）
  getSettings() {
    return request.get('/settings')
  },

  // 保存系统设置（仅管理员）
  updateSettings(data) {
    return request.put('/settings', data)
  },

  // 用已保存的 SMTP 配置发测试邮件（仅管理员）
  testMail(data) {
    return request.post('/settings/test-mail', data)
  },
}
