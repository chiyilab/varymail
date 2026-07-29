import request from './request'

export const mailboxApi = {
  // 分页列表（仅管理员），params: { page, pageSize, keyword, status }
  list(params) {
    return request.get('/mailboxes', { params })
  },

  // 批量导入，items: [{ email, password, client_id, refresh_token }]，
  // services: 应用于本次全部导入邮箱的已注册服务名
  import(items, services = []) {
    return request.post('/mailboxes/import', { items, services })
  },

  // 删除
  remove(id) {
    return request.delete(`/mailboxes/${id}`)
  },

  // 批量删除
  batchDelete(ids) {
    return request.post('/mailboxes/batch-delete', { ids })
  },

  // 某邮箱已购服务详情（名称/logo/发件邮箱/验证码正则）
  services(id) {
    return request.get(`/mailboxes/${id}/services`)
  },

  // 取件：拉某邮箱邮件头部，params: { page, pageSize, sender }
  messages(id, params) {
    return request.get(`/mailboxes/${id}/messages`, { params })
  },

  // 取单封完整正文
  message(id, msgId) {
    return request.get(`/mailboxes/${id}/messages/${encodeURIComponent(msgId)}`)
  },

  // SSE 实时新邮件流地址（token 走 Authorization 头，见 utils/sse.js）
  streamUrl(id, sender) {
    const q = new URLSearchParams()
    if (sender) q.set('sender', sender)
    const qs = q.toString()
    return `/api/mailboxes/${id}/stream${qs ? '?' + qs : ''}`
  },

  // SSE 验证状态流地址：监听指定邮箱的验证结果，逐条推送
  statusStreamUrl(ids) {
    return `/api/mailboxes/status-stream?${new URLSearchParams({ ids: ids.join(',') })}`
  },
}
