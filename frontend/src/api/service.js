import request from './request'

export const serviceApi = {
  // 服务列表（仅管理员，后端走 Redis 缓存），params 支持 keyword / stock / status 过滤
  list(params = {}) {
    return request.get('/services', { params })
  },

  // 新建服务
  create(data) {
    return request.post('/services', data)
  },

  // 更新服务
  update(id, data) {
    return request.put(`/services/${id}`, data)
  },

  // 删除服务
  remove(id) {
    return request.delete(`/services/${id}`)
  },
}
