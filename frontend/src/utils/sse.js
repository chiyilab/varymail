import { getToken } from '@/api/request'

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
