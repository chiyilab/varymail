import request from './request'

export const noticeApi = {
  // 当前公告与该用户是否已读
  get() {
    return request.get('/me/notice')
  },
  // 标记已读
  markSeen() {
    return request.post('/me/notice/seen')
  },
}
