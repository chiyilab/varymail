import request from './request'

export const userApi = {
  // Get users list with pagination and search
  getUsers(params) {
    return request.get('/users', { params })
  },

  // Get single user
  getUser(id) {
    return request.get(`/users/${id}`)
  },

  // Create user
  createUser(data) {
    return request.post('/users', data)
  },

  // Update user
  updateUser(id, data) {
    return request.put(`/users/${id}`, data)
  },

  // Delete user
  deleteUser(id) {
    return request.delete(`/users/${id}`)
  },

  // 后台充值（人民币金额）
  recharge(id, amount) {
    return request.post(`/users/${id}/recharge`, { amount })
  },

  // Get dashboard stats
  getStats() {
    return request.get('/stats')
  },

  // Health check
  healthCheck() {
    return request.get('/health')
  },
}
