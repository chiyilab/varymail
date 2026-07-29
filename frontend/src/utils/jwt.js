/* 解码 JWT payload（不校验签名，签名由后端校验；仅用于读取展示信息） */
export function decodeJwtPayload(token) {
  try {
    const base64 = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    const json = decodeURIComponent(
      atob(base64)
        .split('')
        .map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join('')
    )
    return JSON.parse(json)
  } catch {
    return null
  }
}

/* 从 JWT 中提取用户基本信息（uid/name/role），token 无效或已过期返回 null */
export function userFromToken(token) {
  const payload = decodeJwtPayload(token)
  if (!payload?.uid) return null
  if (payload.exp && payload.exp * 1000 < Date.now()) return null
  return { id: payload.uid, name: payload.name || '', role: payload.role || 'user' }
}
