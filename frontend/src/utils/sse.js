import { getToken, setToken } from '@/api/request'

/**
 * 用 fetch 流式读取 SSE，token 走 Authorization 头（EventSource 无法带请求头）。
 * handlers: { 事件名: (data字符串) => void }，onError 每次断开时回调（可选）。
 * 断开后自动重连（2 秒间隔），调用返回对象的 close() 停止。
 */
export function openSSE(url, handlers, onError) {
  const ctrl = new AbortController()
  let closed = false

  async function run() {
    while (!closed) {
      try {
        const res = await fetch(url, {
          headers: { Authorization: `Bearer ${getToken()}`, Accept: 'text/event-stream' },
          signal: ctrl.signal,
        })
        // JWT 满 2h 后端会在 SSE 响应头下发续签 token，必须落盘：
        // 否则宽限期后旧 token 失效，SSE 重连与其他请求都会被误判"别处登录"
        const newToken = res.headers.get('x-new-token')
        if (newToken) setToken(newToken)
        if (res.status === 401) {
          // 登录失效（被挤下线/凭证过期）：与 axios 拦截器一致——清本地凭证、
          // 触发全局登录弹窗，并停止重连（无有效凭证时重连只会持续 401）。
          // 重新登录后回到页面时视图重新挂载会再次 openSSE。
          let msg = '登录已过期，请重新登录'
          try {
            const body = await res.json()
            if (body?.message) msg = body.message
          } catch { /* 响应体非 JSON 时用默认文案 */ }
          if (getToken()) {
            setToken('')
            window.dispatchEvent(new CustomEvent('vm-auth-expired', { detail: msg }))
          }
          return
        }
        if (!res.ok || !res.body) throw new Error(`SSE ${res.status}`)
        const reader = res.body.getReader()
        const decoder = new TextDecoder()
        let buf = ''
        let event = 'message'
        let data = ''
        for (;;) {
          const { value, done } = await reader.read()
          if (done) break
          buf += decoder.decode(value, { stream: true })
          let idx
          while ((idx = buf.indexOf('\n')) >= 0) {
            const line = buf.slice(0, idx).replace(/\r$/, '')
            buf = buf.slice(idx + 1)
            if (line === '') {
              if (data !== '') handlers[event]?.(data.replace(/\n$/, ''))
              event = 'message'
              data = ''
            } else if (line.startsWith('event:')) {
              event = line.slice(6).trim()
            } else if (line.startsWith('data:')) {
              data += line.slice(5).trimStart() + '\n'
            }
            // 以冒号开头的注释行（心跳）直接忽略
          }
        }
      } catch {
        /* 断开：下面统一走重连 */
      }
      if (closed) return
      onError?.()
      if (closed) return
      await new Promise((r) => setTimeout(r, 2000))
    }
  }
  run()

  return {
    close() {
      closed = true
      ctrl.abort()
    },
  }
}
