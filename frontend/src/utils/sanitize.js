import DOMPurify from 'dompurify'

/* 渲染前给所有链接加上安全属性，防止钓鱼页拿到 window.opener */
DOMPurify.addHook('afterSanitizeAttributes', (node) => {
  if (node.tagName === 'A') {
    node.setAttribute('target', '_blank')
    node.setAttribute('rel', 'noopener noreferrer')
  }
})

/* 邮件正文 HTML 消毒：去除脚本/事件/危险标签，防止恶意邮件 XSS */
export function sanitizeMailHtml(html) {
  return DOMPurify.sanitize(html || '', {
    FORBID_TAGS: ['form', 'input', 'button', 'iframe', 'object', 'embed'],
    USE_PROFILES: { html: true },
  })
}
