import request from './request'

export const uploadApi = {
  // 上传图片（仅管理员），返回 { url }；replace 传被替换的旧图 URL，服务端会删除旧文件
  image(file, replace = '') {
    const fd = new FormData()
    fd.append('file', file)
    if (replace) fd.append('replace', replace)
    return request.post('/upload', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
  },
}
