import request from './request'

export const orderApi = {
  // 充值订单列表（仅管理员）：page/pageSize/keyword/status/method
  list(params) {
    return request.get('/orders', { params })
  },

  // 我的充值订单（当前登录用户）：page/pageSize/keyword/status
  my(params) {
    return request.get('/my/orders', { params })
  },
}
