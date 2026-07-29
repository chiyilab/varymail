import request from './request'

export const dashboardApi = {
  // 仪表盘统计（仅管理员）
  get() {
    return request.get('/dashboard')
  },
}
