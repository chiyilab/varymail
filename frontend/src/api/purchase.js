import request from './request'

export const purchaseApi = {
  // 取件权购买记录（仅管理员）：page/pageSize/keyword/status
  list(params) {
    return request.get('/purchases', { params })
  },

  // 购买面板可购服务列表（登录用户）：返回 { items:[{id,name,logo,stock}], price }
  shopServices() {
    return request.get('/shop/services')
  },

  // 首页公开橱窗（无需登录）：返回 { items:[{name,logo,stock,sold}] }
  showcase() {
    return request.get('/shop/showcase')
  },

  // 购买某服务的取件权：验活挑活邮箱、扣积分，返回 { item, points }
  buy(serviceId) {
    return request.post('/my/purchases', { service_id: serviceId })
  },

  // 我的取件权列表：page/pageSize/keyword/status，状态实时联动邮箱
  mine(params) {
    return request.get('/my/purchases', { params })
  },

  // 取件：拉所购邮箱邮件头部，params: { page, pageSize }（发件人由后端锁定）
  messages(id, params) {
    return request.get(`/my/purchases/${id}/messages`, { params })
  },

  // 取单封完整正文
  message(id, msgId) {
    return request.get(`/my/purchases/${id}/messages/${encodeURIComponent(msgId)}`)
  },

  // SSE 实时新邮件流地址（token 走 Authorization 头，见 utils/sse.js）
  streamUrl(id) {
    return `/api/my/purchases/${id}/stream`
  },
}
