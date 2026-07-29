import request from './request'

export const payApi = {
  /* 下单：{ amount, channel: 'wxpay' | 'alipay' } */
  create(data) {
    return request.post('/pay/orders', data)
  },

  /* 订单状态（弹窗轮询兜底） */
  get(orderNo) {
    return request.get(`/pay/orders/${orderNo}`)
  },

  /* 继续支付：未过期复用原二维码，已过期/取消则重新下单 */
  continue(orderNo) {
    return request.post(`/pay/orders/${orderNo}/continue`)
  },

  /* 长轮询等待支付结果：后端挂起不回复，到账/超时才响应（最长挂到订单过期） */
  wait(orderNo, signal) {
    return request.get(`/pay/orders/${orderNo}/wait`, { timeout: 0, signal })
  },
}
