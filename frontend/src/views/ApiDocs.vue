<template>
  <section class="page">
    <div class="page-inner docs-layout">
      <!-- side nav -->
      <aside class="docs-nav">
        <div class="dn-label">API 文档</div>
        <a
          v-for="s in sections"
          :key="s.id"
          :href="'#'+s.id"
          class="dn-item"
          :class="{active: activeId === s.id}"
          @click.prevent="goTo(s.id)"
        >{{ s.title }}</a>
      </aside>

      <!-- content -->
      <div class="docs-body">
        <h1 class="docs-title">VarYMail API</h1>
        <p class="docs-intro">
          通过 HTTP API 完成购买取件权、查询取件权和拉取邮件的全部操作，适合批量注册、自动化脚本等场景。
          所有接口均为 JSON 格式，需要在请求头携带你的 API Key。
        </p>

        <div class="docs-sec" id="auth">
          <h2 class="sec-t">认证</h2>
          <p class="sec-p">在「用户设置」页生成 API Key，每次请求通过 <code>Authorization</code> 头传入（也兼容登录后的 JWT token）：</p>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button><span class="c-cm"># 请求头</span>
Authorization: Bearer YOUR_API_KEY</pre>
          <p class="sec-p">所有接口统一返回 <code>{ "code": 200, "message": "success", "data": … }</code>，失败时 <code>code</code> 为对应错误码。</p>
        </div>

        <div class="docs-sec" id="services">
          <h2 class="sec-t">服务列表</h2>
          <div class="ep"><span class="method get">GET</span><code class="ep-path">/api/shop/services</code></div>
          <p class="sec-p">获取在售服务列表（下单时需要其中的 <code>id</code>）及取件单价。</p>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button>curl -H "Authorization: Bearer YOUR_API_KEY" \
  "https://api.varymail.io/api/shop/services"</pre>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button><span class="c-cm">// 响应 data</span>
{
  "items": [
    { "id": 3, "name": "netflix", "logo": "…", "stock": "ok", "available": 236 }
  ],
  "price": 1.5
}</pre>
          <div class="err-table field-table">
            <div class="err-row head"><span>字段</span><span>说明</span></div>
            <div class="err-row"><span><code>items[].id</code></span><span>服务 ID，下单时作为 <code>service_id</code> 传入</span></div>
            <div class="err-row"><span><code>items[].name</code></span><span>服务名称（如 netflix）</span></div>
            <div class="err-row"><span><code>items[].logo</code></span><span>服务图标 URL</span></div>
            <div class="err-row"><span><code>items[].stock</code></span><span>库存档位：<code>ok</code> 充足（可用邮箱 100+）、<code>low</code> 少量（1-99）、<code>out</code> 无库存</span></div>
            <div class="err-row"><span><code>items[].available</code></span><span>当前可用邮箱数量（实时统计，与后台服务列表同口径）</span></div>
            <div class="err-row"><span><code>price</code></span><span>取件单价（元/次）</span></div>
          </div>
        </div>

        <div class="docs-sec" id="buy">
          <h2 class="sec-t">购买取件权</h2>
          <div class="ep"><span class="method post">POST</span><code class="ep-path">/api/my/purchases</code></div>
          <p class="sec-p">按服务 <code>id</code> 下单（与「购买邮箱」页面同一接口），成功后扣除余额并返回分配的邮箱地址。</p>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button>curl -X POST \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "service_id": 3 }' \
  https://api.varymail.io/api/my/purchases</pre>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button><span class="c-cm">// 响应 data</span>
{
  "item": {
    "id": 128,
    "email": "kw3f9x@varymail.io",
    "service": "netflix",
    "status": "active",
    "created_at": "2026-07-27 09:12"
  },
  "balance": 8.5
}</pre>
          <div class="err-table field-table">
            <div class="err-row head"><span>字段</span><span>说明</span></div>
            <div class="err-row"><span><code>item.id</code></span><span>取件权 ID，后续拉取邮件用它</span></div>
            <div class="err-row"><span><code>item.email</code></span><span>分配到的邮箱地址，拿去目标网站注册</span></div>
            <div class="err-row"><span><code>item.service</code></span><span>所购服务名称</span></div>
            <div class="err-row"><span><code>item.status</code></span><span><code>active</code> 有效 / <code>expired</code> 已失效</span></div>
            <div class="err-row"><span><code>item.created_at</code></span><span>购买时间</span></div>
            <div class="err-row"><span><code>balance</code></span><span>扣费后的账户余额</span></div>
          </div>
        </div>

        <div class="docs-sec" id="code">
          <h2 class="sec-t">获取验证码</h2>
          <div class="ep"><span class="method get">GET</span><code class="ep-path">/api/my/purchases/{id}/code</code></div>
          <p class="sec-p">按取件权 <code>id</code> 取最新一封来信（含垃圾箱，发件人锁定为所购服务），并用后台配置的验证码规则提取 <code>code</code>。没有邮件时返回空对象 <code>{}</code>；有邮件但匹配不到验证码时 <code>code</code> 为空字符串。仅支持 API Key 访问。</p>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button>curl -H "Authorization: Bearer YOUR_API_KEY" \
  "https://api.varymail.io/api/my/purchases/128/code"</pre>
          <pre class="code"><button class="code-copy" title="复制" @click="copyCode($event)"><CopyOutline class="cc-ic" /></button><span class="c-cm">// 响应 data</span>
{
  "id": "msg_71h3d2",
  "from": "info@account.netflix.com",
  "code": "824913",
  "received_at": "2026-07-24T08:12:30Z"
}</pre>
          <div class="err-table field-table">
            <div class="err-row head"><span>字段</span><span>说明</span></div>
            <div class="err-row"><span><code>id</code></span><span>邮件 ID</span></div>
            <div class="err-row"><span><code>from</code></span><span>发件人地址（锁定为所购服务的发件地址）</span></div>
            <div class="err-row"><span><code>code</code></span><span>按服务配置的正则提取到的验证码，匹配不到为 <code>""</code></span></div>
            <div class="err-row"><span><code>received_at</code></span><span>收件时间（ISO 8601）</span></div>
          </div>
        </div>

        <div class="docs-sec" id="errors">
          <h2 class="sec-t">错误码</h2>
          <div class="err-table">
            <div class="err-row head"><span>状态码</span><span>说明</span></div>
            <div class="err-row"><span><code>401</code></span><span>API Key 缺失或无效</span></div>
            <div class="err-row"><span><code>402</code></span><span>余额不足，请先充值</span></div>
            <div class="err-row"><span><code>403</code></span><span>无权访问该取件权或邮箱已失效</span></div>
            <div class="err-row"><span><code>404</code></span><span>取件权或服务不存在</span></div>
            <div class="err-row"><span><code>409</code></span><span>该服务暂时无可用邮箱</span></div>
            <div class="err-row"><span><code>502</code></span><span>取件失败，邮箱可能已失效</span></div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { CopyOutline } from '@vicons/ionicons5'

async function copyCode(e) {
  const btn = e.currentTarget
  const pre = btn.closest('pre')
  const text = Array.from(pre.childNodes)
    .filter(n => n !== btn)
    .map(n => n.textContent)
    .join('')
    .trim()
  try {
    await navigator.clipboard.writeText(text)
    btn.classList.add('copied')
    setTimeout(() => btn.classList.remove('copied'), 1200)
  } catch (err) { /* clipboard unavailable */ }
}

const sections = [
  { id: 'auth', title: '认证' },
  { id: 'services', title: '服务列表' },
  { id: 'buy', title: '购买取件权' },
  { id: 'code', title: '获取验证码' },
  { id: 'errors', title: '错误码' },
]

const activeId = ref('auth')
let lockUntil = 0

function goTo(id) {
  activeId.value = id
  lockUntil = Date.now() + 800
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  history.replaceState(null, '', '#' + id)
}

function onScroll() {
  if (Date.now() < lockUntil) return
  const offset = 120
  let cur = sections[0].id
  for (const s of sections) {
    const el = document.getElementById(s.id)
    if (el && el.getBoundingClientRect().top <= offset) cur = s.id
  }
  activeId.value = cur
}

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
  onScroll()
})
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<style scoped>
.page { padding-top: calc(var(--nav-h) + 36px); padding-bottom: 96px; }
.page-inner { max-width: 1304px; margin: 0 auto; padding: 0 32px; }

.docs-layout { display: grid; grid-template-columns: 200px 1fr; gap: 48px; align-items: start; }

.docs-nav { position: sticky; top: calc(var(--nav-h) + 24px); display: flex; flex-direction: column; gap: 2px; }
.dn-label { font-size: 11px; font-weight: 700; letter-spacing: 1.2px; text-transform: uppercase; color: var(--ink-4); padding: 0 12px 10px; }
.dn-item {
  padding: 8px 12px; border-radius: var(--r-s); font-size: 13.5px;
  color: var(--ink-3); text-decoration: none; transition: var(--t);
}
.dn-item:hover { background: var(--cream-2); color: var(--ink); }
.dn-item.active { background: var(--terra-soft); color: var(--terra); font-weight: 600; }

.docs-title { font-size: clamp(26px, 3vw, 34px); font-weight: 800; color: var(--ink); margin-bottom: 12px; }
.docs-intro { font-size: 14.5px; color: var(--ink-3); line-height: 1.9; max-width: 640px; margin-bottom: 40px; }

.docs-sec { margin-bottom: 44px; scroll-margin-top: calc(var(--nav-h) + 20px); }
.sec-t { font-size: 19px; font-weight: 800; color: var(--ink); margin-bottom: 12px; }
.sec-p { font-size: 14px; color: var(--ink-3); line-height: 1.85; margin-bottom: 14px; }
.sec-p code { background: var(--cream-2); border: 1px solid var(--border); border-radius: 5px; padding: 1px 6px; font-size: 12.5px; }

.ep { display: flex; align-items: center; gap: 10px; margin-bottom: 12px; flex-wrap: wrap; }
.method {
  font-size: 11px; font-weight: 800; letter-spacing: .5px;
  padding: 4px 10px; border-radius: 6px; color: white;
}
.method.get { background: var(--sage); }
.method.post { background: var(--terra); }
.ep-path { font-size: 13.5px; font-weight: 600; color: var(--ink); font-family: ui-monospace, monospace; }

.code {
  position: relative;
  background: #101828; color: #d7e0f0;
  border-radius: 12px; padding: 48px 18px 16px;
  font-size: 12.5px; line-height: 1.75; font-family: ui-monospace, monospace;
  overflow-x: auto; margin-bottom: 12px; white-space: pre;
  box-shadow: 0 10px 28px rgba(16,24,40,.18);
}
.code::after {
  content: ''; position: absolute; top: 0; left: 0; right: 0; height: 34px;
  background: rgba(255,255,255,.05); border-bottom: 1px solid rgba(255,255,255,.07);
  border-radius: 12px 12px 0 0; pointer-events: none;
}
.code::before {
  content: ''; position: absolute; top: 11px; left: 16px; z-index: 1;
  width: 12px; height: 12px; border-radius: 50%; background: #ff5f57;
  box-shadow: 20px 0 0 #febc2e, 40px 0 0 #28c840;
}
.code-copy {
  position: absolute; top: 6px; right: 10px; z-index: 1;
  width: 24px; height: 24px; border: none; border-radius: 6px;
  background: transparent; color: rgba(255,255,255,.45); cursor: pointer;
  display: flex; align-items: center; justify-content: center; transition: var(--t);
}
.code-copy:hover { background: rgba(255,255,255,.1); color: white; }
.code-copy.copied { color: #28c840; }
.cc-ic { width: 14px; height: 14px; }
.c-cm { color: #6b7a95; }

.err-table { border: 1px solid var(--border); border-radius: var(--r-l); overflow: hidden; }
.field-table { margin-bottom: 12px; }
.field-table .err-row { grid-template-columns: 180px 1fr; }
.err-row { display: grid; grid-template-columns: 110px 1fr; gap: 16px; padding: 11px 18px; font-size: 13.5px; color: var(--ink-2); border-bottom: 1px solid var(--border); }
.err-row:last-child { border-bottom: none; }
.err-row.head { background: var(--cream-2); font-size: 12px; font-weight: 700; color: var(--ink-3); }
.err-row code { background: var(--cream-2); border: 1px solid var(--border); border-radius: 5px; padding: 1px 7px; font-size: 12px; }

@media (max-width: 900px) {
  .docs-layout { grid-template-columns: 1fr; }
  .docs-nav { position: static; flex-direction: row; flex-wrap: wrap; }
  .dn-label { width: 100%; }
}
</style>



