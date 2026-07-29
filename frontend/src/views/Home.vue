<template>
  <!-- ① HERO ── -->
  <section class="hero">
    <div class="hero-panel">
    <div class="hero-inner">
      <div class="hero-left">
        <div class="hero-badge animate-in">
          <span class="hb-dot"></span> 按服务取件 · 一号多卖
        </div>

        <h1 class="hero-h1 animate-in" style="animation-delay:.06s">
          按服务买邮箱取件权<br><em>只为需要的部分付钱</em>
        </h1>

        <p class="hero-sub animate-in" style="animation-delay:.12s">
          你往往只需要收一个服务的邮件，何必买下整个邮箱。
          按服务购买取件权限——收信实时、彼此隔离、同服务独享，花更少的钱办同样的事。
        </p>

        <div class="hero-actions animate-in" style="animation-delay:.18s">
          <router-link to="/buy" class="btn btn-primary btn-lg">
            立即购买
            <ArrowForwardOutline class="btn-ic" />
          </router-link>
          <a href="#services" class="btn btn-outline btn-lg">查看热门服务</a>
        </div>

        <div class="hero-trust animate-in" style="animation-delay:.24s">
          <span><CheckmarkOutline class="trust-ic" /> 统一价 ¥{{ priceOurs }}/个</span>
          <span><CheckmarkOutline class="trust-ic" /> 真实长期邮箱</span>
          <span><CheckmarkOutline class="trust-ic" /> 同服务独享</span>
          <span><CheckmarkOutline class="trust-ic" /> 即买即用</span>
        </div>
      </div>

      <!-- 右侧：下单窗 + 实时来信浮层 -->
      <div class="hero-visual animate-in" style="animation-delay:.26s">
        <div class="order-card" v-if="orderServices.length">
          <div class="oc-title">选择你的服务</div>
          <div class="oc-opt" v-for="(s, i) in orderServices" :key="i" :class="{active: s.active}">
            <span class="oc-icon"><img :src="s.logo" width="16" height="16" alt=""></span>
            {{ s.name }}
            <span v-if="s.active" class="oc-check"><CheckmarkOutline /></span>
          </div>
          <div class="oc-title" style="margin-top:18px">分配邮箱</div>
          <div class="oc-mail">a****3@outlook.com</div>
          <router-link to="/dashboard" class="btn btn-primary oc-btn">开始收件</router-link>
        </div>

        <div class="notify-card" v-if="notifications.length">
          <div class="nc-head">收件箱 · 最新邮件</div>
          <div class="nc-row" v-for="(m, i) in notifications" :key="i" :style="{animationDelay: (i*0.15)+'s'}">
            <span class="nc-icon"><img :src="m.logo" width="18" height="18" alt=""></span>
            <div class="nc-body">
              <div class="nc-name">{{ m.service }}</div>
              <div class="nc-desc">{{ m.text }}</div>
            </div>
            <span class="nc-time">{{ m.time }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 面板内数据条 -->
    <div class="hero-stats">
      <div class="stat"><span class="stat-v">海量</span><span class="stat-l">服务可选</span></div>
      <div class="stat"><span class="stat-v">秒级</span><span class="stat-l">验证码到达</span></div>
      <div class="stat"><span class="stat-v">独享</span><span class="stat-l">同服务不共用</span></div>
      <div class="stat"><span class="stat-v">全天候</span><span class="stat-l">随时可取件</span></div>
    </div>
    </div>

    <!-- 品牌条 -->
    <div class="brand-strip animate-in" style="animation-delay:.34s" v-if="brands.length">
      <p>支持 <b>各类主流服务</b> 的邮件接收与验证码提取</p>
      <div class="brand-marquee" :class="{ static: !brandScroll }">
        <div class="brand-track" :class="{ scroll: brandScroll }">
          <span v-for="(b, i) in (brandScroll ? [...brands, ...brands] : brands)" :key="i" class="brand-item"><img :src="b.logo" width="16" height="16" alt=""> {{ b.name }}</span>
        </div>
      </div>
      <small>与所列品牌无关联，仅表示可接收其邮件</small>
    </div>
  </section>

  <!-- ② 热门服务 ── -->
  <section class="section" id="services" v-if="hotServices.length">
    <div class="sec-head">
      <span class="eyebrow">热门服务</span>
      <h2 class="sec-h2">今日热门服务</h2>
      <p class="sec-sub">按服务购买取件权，选好即用。</p>
    </div>

    <div class="svc-table">
      <div class="svc-thead">
        <span>服务</span><span class="svc-sold">已售取件权</span><span>库存</span><span></span>
      </div>
      <div class="svc-row" v-for="(s, i) in hotServices" :key="s.name" :style="{animationDelay: i*0.05+'s'}">
        <span class="svc-cell-name"><span class="svc-icon"><img :src="s.logo" width="20" height="20" alt=""></span><span class="svc-name">{{ s.name }}</span></span>
        <span class="svc-sold">{{ s.sold }} 次</span>
        <span class="svc-stock" :class="{low: s.stock !== 'ok'}">{{ stockText[s.stock] || '充足' }}</span>
        <router-link to="/buy" class="btn btn-primary svc-btn">立即购买</router-link>
      </div>
    </div>
  </section>

  <!-- ③ 痛点场景 ── -->
  <section class="section">
    <div class="sec-head">
      <span class="eyebrow">为什么需要它</span>
      <h2 class="sec-h2">这些场景你肯定遇到过</h2>
      <p class="sec-sub">为了收一封验证邮件，真的需要买下整个邮箱吗？</p>
    </div>
    <div class="pain-grid">
      <div class="pain-card" v-for="(p, i) in pains" :key="i" :style="{animationDelay: i*0.08+'s'}">
        <h3 class="pain-h">{{ p.title }}</h3>
        <p class="pain-p">{{ p.desc }}</p>
      </div>
    </div>
  </section>

  <!-- ④ 核心优势 ── -->
  <section class="section feat-section">
    <div class="feat-layout">
      <div class="feat-aside">
        <span class="eyebrow">核心优势</span>
        <h2 class="sec-h2">为什么能更便宜</h2>
        <p class="sec-sub">一个邮箱按服务拆开卖，资源利用率翻倍，成本摊薄——你省钱，我们持续供货。</p>
      </div>

      <div class="feat-grid">
        <div class="feat-card" v-for="(f, i) in feats" :key="f.title" :style="{animationDelay: i*0.08+'s'}">
          <div class="fc-num">{{ String(i+1).padStart(2,'0') }}</div>
          <h3 class="fc-h">{{ f.title }}</h3>
          <p class="fc-p">{{ f.desc }}</p>
        </div>
      </div>
    </div>
  </section>

  <!-- ⑤ 价格 ── -->
  <section class="section price-section">
    <div class="sec-head">
      <span class="eyebrow">价格</span>
      <h2 class="sec-h2">所有服务，一个价格</h2>
      <p class="sec-sub">不玩套餐套路——按服务取件统一价，只有市场价的三分之一。</p>
    </div>

    <div class="price-card">
      <div class="pc-side pc-market">
        <div class="pc-label">市场价 · 整邮购买</div>
        <div class="pc-price"><s>¥{{ priceOther }}</s><span class="pc-unit">/ 个</span></div>
        <p class="pc-desc">其他平台要买下整个邮箱，用不到的部分也得一并付钱</p>
      </div>
      <div class="pc-vs">VS</div>
      <div class="pc-side pc-ours">
        <span class="pc-save">立省 {{ savePct }}%</span>
        <div class="pc-label">VarYMail · 按服务取件</div>
        <div class="pc-price">¥{{ priceOurs }}<span class="pc-unit">/ 个</span></div>
        <p class="pc-desc">只买你要的那个服务，所有服务统一价，无隐藏费用</p>
        <router-link to="/buy" class="btn pc-btn">立即购买 <ArrowForwardOutline class="btn-ic" /></router-link>
      </div>
    </div>
  </section>

  <!-- ⑥ HOW — 三步 ── -->
  <section class="section" id="how">
    <div class="sec-head">
      <span class="eyebrow">开始使用</span>
      <h2 class="sec-h2">三步拿到验证码</h2>
      <p class="sec-sub">全程网页操作，不用配置任何邮箱客户端。</p>
    </div>

    <div class="how-steps">
      <div class="how-line"></div>
      <div class="hs-item" v-for="(s,i) in steps" :key="i">
        <div class="hs-badge">{{ String(i+1).padStart(2,'0') }}</div>
        <h4 class="hs-h">{{ s.title }}</h4>
        <p class="hs-p">{{ s.desc }}</p>
      </div>
    </div>
  </section>

  <!-- ⑦ 用户评价 ── -->
  <section class="section reviews-section">
    <div class="sec-head">
      <span class="eyebrow">用户评价</span>
      <h2 class="sec-h2">用户怎么说</h2>
    </div>

    <div class="rev-grid">
      <div class="rev-card" v-for="(r, i) in reviews" :key="i" :style="{animationDelay: i*0.06+'s'}">
        <div class="rev-stars"><Star v-for="n in 5" :key="n" class="rev-star" /></div>
        <p class="rev-text">{{ r.text }}</p>
        <div class="rev-user">
          <span class="rev-avatar" :style="{background: r.bg}">{{ r.name[0] }}</span>
          <span class="rev-name">{{ r.name }}</span>
        </div>
      </div>
    </div>
  </section>

  <!-- ⑧ FAQ ── -->
  <section class="section">
    <div class="sec-head">
      <span class="eyebrow">常见问题</span>
      <h2 class="sec-h2">常见问题</h2>
    </div>

    <div class="faq-list">
      <details class="faq" v-for="f in faqs" :key="f.q">
        <summary>{{ f.q }}<span class="faq-mark"><AddOutline /></span></summary>
        <p>{{ f.a }}</p>
      </details>
    </div>
  </section>

  <!-- ⑨ CTA ── -->
  <section class="cta-wrap">
    <div class="cta-inner">
      <h2 class="cta-h2">花更少的钱，办同样的事</h2>
      <p class="cta-note">每个服务仅 ¥{{ priceOurs }}——选好服务，拿到邮箱，打开收件页等验证码</p>
      <div class="cta-btns">
        <router-link to="/buy" class="btn btn-cta btn-lg">立即免费开始</router-link>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ArrowForwardOutline, CheckmarkOutline, Star, AddOutline } from '@vicons/ionicons5'
import { useSiteStore } from '@/stores/site'
import { purchaseApi } from '@/api/purchase'

/* 价格对比：后台可配置，立省百分比自动计算 */
const site = useSiteStore()
const priceOther = computed(() => site.config.priceOther || 0.06)
const priceOurs = computed(() => site.config.priceOurs || 0.02)
const savePct = computed(() => {
  const p = Math.round((1 - priceOurs.value / priceOther.value) * 100)
  return p > 0 ? p : 0
})

/* 首页橱窗：走马灯 / 下单窗 / 热门服务均来自公开接口 */
const showcase = ref([])
onMounted(async () => {
  try {
    const res = await purchaseApi.showcase()
    showcase.value = res.data.items || []
  } catch (e) { /* 接口异常时相关板块自动隐藏 */ }
})

// 下单窗：取最前面的两个服务；只有一个则重复展示；没有则隐藏板块
const orderServices = computed(() => {
  const list = showcase.value
  if (!list.length) return []
  const two = list.length >= 2 ? list.slice(0, 2) : [list[0], list[0]]
  return two.map((s, i) => ({ logo: s.logo, name: s.name, active: i === 0 }))
})

const brands = computed(() => showcase.value.map(s => ({ logo: s.logo, name: s.name })))
// 服务少时不滚动、居中静态展示；多了才走马灯循环
const brandScroll = computed(() => brands.value.length > 8)

const stockText = { ok: '充足', low: '少量', out: '缺货' }
const hotServices = computed(() =>
  [...showcase.value].sort((a, b) => (b.sold || 0) - (a.sold || 0)).slice(0, 6)
    .map(s => ({ logo: s.logo, name: s.name, sold: (s.sold || 0).toLocaleString(), stock: s.stock }))
)

// 实时来信演示：跟随第一个上架服务
const notifications = computed(() => {
  const first = showcase.value[0]
  if (!first) return []
  return [
    { logo: first.logo, service: first.name, text: '注册验证码：8 2 4 9 …', time: '刚刚' },
    { logo: first.logo, service: first.name, text: '登录确认邮件', time: '2 分钟前' },
    { logo: first.logo, service: first.name, text: '欢迎邮件已送达', time: '5 分钟前' },
  ]
})

const feats = [
  {
    icon:'🧩', title:'按服务隔离',
    desc:'每个买家只能取自己所购服务的邮件，平台按发件方路由，彼此完全不可见、互不干扰。',
    bg:'rgba(43,80,224,.12)', c:'#2b50e0',
  },
  {
    icon:'♻️', title:'一号多卖',
    desc:'同一个邮箱按不同服务拆开出售，资源利用率翻倍，成本摊薄，价格自然打下来。',
    bg:'rgba(23,160,94,.12)', c:'#17a05e',
  },
  {
    icon:'📮', title:'真实长期邮箱',
    desc:'不是临时邮箱——长期有效、可持续收信，注册的账号不怕失联，随时回来取件。',
    bg:'rgba(14,147,211,.12)', c:'#0e93d3',
  },
  {
    icon:'⚡', title:'即买即用',
    desc:'下单后立即分配，打开收件页就能等信，验证码秒级到达，无需配置任何客户端。',
    bg:'rgba(232,164,23,.14)', c:'#c98c10',
  },
]

const steps = [
  { icon:'🛒', title:'选服务', desc:'挑选你要注册/接码的服务（某网站、某 App），只需要这一个服务的邮件。' },
  { icon:'🔑', title:'买取件权', desc:'不买整个邮箱，只买这个服务的取件权限——只为需要的部分付费，更划算。' },
  { icon:'📥', title:'实时收信', desc:'验证码、确认信实时送达收件页，你只看得到自己买的那个服务的邮件。' },
]

const reviews = [
  { name:'阿凯', text:'比整买邮箱划算太多了，我只要收 Netflix 的信，买个取件权就够，秒到账秒收信。', bg:'rgba(43,80,224,.16)' },
  { name:'Momo', text:'验证码基本秒到，收件页一直开着就行，不用配置什么客户端，体验很顺。', bg:'rgba(23,160,94,.16)' },
  { name:'老周', text:'担心过隔离问题，实测别人根本看不到我的邮件，同服务也是独享的，放心了。', bg:'rgba(14,147,211,.16)' },
  { name:'Tina', text:'长期邮箱这点很关键，之前用临时邮箱的号全废了，这里随时能回来收二验。', bg:'rgba(232,164,23,.18)' },
  { name:'小北', text:'客服响应快，下单后马上分配好，页面也好看，用着舒服。', bg:'rgba(43,80,224,.16)' },
  { name:'Leo', text:'一个服务一个权限，按需买不浪费，省下来的钱又能多开几个号。', bg:'rgba(23,160,94,.16)' },
]

const pains = [
  { title:'只用一次，却要整箱买单', desc:'只为收一封验证码买下整个邮箱，剩下的收件能力全部闲置浪费，成本全由你一人承担。' },
  { title:'临时邮箱，账号说废就废', desc:'临时邮箱几小时就失效，之后要重置密码、二次验证时取不到件，注册的账号全部失联。' },
  { title:'共享邮箱，邮件互相可见', desc:'粗暴共享密码的邮箱，谁都能看到你的验证码和隐私邮件，账号安全无从谈起。' },
]

const faqs = computed(() => [
  {
    q:'价格怎么算？',
    a:`所有服务统一价 ¥${priceOurs.value} / 个——市场上整邮购买约 ¥${priceOther.value} / 个。买几个付几个，没有隐藏费用。`,
  },
  {
    q:'为什么能比别家便宜？',
    a:'多数人只需要收一个服务的邮件，却要为整个邮箱付费。我们把邮箱按服务拆开卖，一个邮箱服务多个买家，成本摊薄，价格自然打下来。',
  },
  {
    q:'别人会看到我的邮件吗？',
    a:'不会。取件按服务严格隔离——你只能看到你购买服务的来信，其他买家同样只能看到他们自己的，平台按发件方路由。',
  },
  {
    q:'同一个服务会卖给两个人吗？',
    a:'不会。同一个邮箱上，每个服务的取件权只出售一次；你买下后，这个邮箱在该服务上就归你独享。',
  },
  {
    q:'邮箱会过期吗？',
    a:'不会。这是真实的长期邮箱，持续可收信。你注册的账号之后要重置密码、二次验证，随时回来取件即可。',
  },
])
</script>

<style scoped>
em { font-style: normal; color: var(--terra); }

/* ── HERO ── */
.hero {
  padding-top: calc(var(--nav-h) + 20px);
  padding-bottom: 24px;
}
.hero-panel {
  position: relative;
  max-width: 1240px; margin: 0 auto;
  background:
    radial-gradient(ellipse 60% 55% at 82% 0%, rgba(95,124,240,.4), transparent 62%),
    radial-gradient(ellipse 42% 42% at 6% 100%, rgba(14,147,211,.2), transparent 62%),
    radial-gradient(ellipse 36% 36% at 45% 55%, rgba(95,124,240,.12), transparent 70%),
    linear-gradient(160deg, #0b1226 0%, #101c3f 100%);
  border: 1px solid rgba(143,166,255,.16);
  border-radius: var(--r-2xl);
  padding: 64px 0 0;
  overflow: hidden;
}
.hero-panel::before {
  content: ''; position: absolute; inset: 0; pointer-events: none;
  background-image:
    linear-gradient(rgba(143,166,255,.07) 1px, transparent 1px),
    linear-gradient(90deg, rgba(143,166,255,.07) 1px, transparent 1px);
  background-size: 44px 44px;
  mask-image: radial-gradient(ellipse 80% 70% at 50% 30%, black 30%, transparent 75%);
  -webkit-mask-image: radial-gradient(ellipse 80% 70% at 50% 30%, black 30%, transparent 75%);
}
.hero-panel > * { position: relative; }
.hero-inner {
  max-width: 1160px; margin: 0 auto;
  padding: 0 48px;
  display: grid; grid-template-columns: 1.05fr .95fr;
  gap: 56px; align-items: center;
}
.hero-panel .hero-h1 { color: #fff; }
.hero-panel .hero-h1 em {
  background: linear-gradient(92deg, #8fa6ff 10%, #38c6f4 90%);
  -webkit-background-clip: text; background-clip: text;
  -webkit-text-fill-color: transparent; color: transparent;
}
.hero-panel .hero-sub { color: #aab6d4; }
.hero-panel .hero-trust { color: #8f9cc0; }
.hero-panel .hero-badge {
  background: rgba(255,255,255,.07); border-color: rgba(255,255,255,.14);
  color: #cdd6ee;
}
.hero-panel .btn-outline { color: #fff; border-color: rgba(255,255,255,.3); }
.hero-panel .btn-outline:hover { border-color: #8fa6ff; background: rgba(143,166,255,.12); }

.hero-stats {
  margin-top: 56px;
  border-top: 1px solid rgba(255,255,255,.1);
  display: grid; grid-template-columns: repeat(4, 1fr);
  text-align: center;
}
.hero-stats .stat { padding: 28px 16px; }
.hero-stats .stat + .stat { border-left: 1px solid rgba(255,255,255,.1); }
.hero-stats .stat-v {
  display: block; font-weight: 800;
  font-size: clamp(22px, 2.4vw, 30px); color: #8fa6ff; margin-bottom: 4px;
}
.hero-stats .stat-l { font-size: 12.5px; color: #8f9cc0; font-weight: 500; }
.hero-left { display: flex; flex-direction: column; align-items: flex-start; }
.hero-badge {
  display: inline-flex; align-items: center; gap: 8px;
  padding: 7px 16px; border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--cream-2);
  font-size: 13px; font-weight: 500; color: var(--ink-2);
  margin-bottom: 30px;
}
.hb-dot { width: 7px; height: 7px; border-radius: 50%; background: var(--sage); animation: pulse 1.8s ease infinite; }

.hero-h1 {
  font-size: clamp(34px, 4.4vw, 54px);
  font-weight: 800; line-height: 1.22;
  letter-spacing: -.5px;
  color: var(--ink); margin-bottom: 26px;
}
.hero-sub {
  font-size: 16.5px; color: var(--ink-3); line-height: 1.95;
  margin-bottom: 34px; max-width: 480px;
}
.hero-actions { display: flex; gap: 14px; flex-wrap: wrap; margin-bottom: 26px; }
.hero-trust { display: flex; gap: 18px; flex-wrap: wrap; font-size: 13px; color: var(--ink-3); font-weight: 500; }
.hero-trust span { display: inline-flex; align-items: center; gap: 5px; }
.trust-ic { width: 13px; height: 13px; flex-shrink: 0; }

/* order + notify cards */
.hero-visual { position: relative; display: flex; justify-content: center; min-height: 460px; }
.order-card {
  position: absolute; left: 0; top: 12px; z-index: 1;
  width: 236px; background: white;
  border: 1px solid var(--border); border-radius: var(--r-xl);
  box-shadow: 0 20px 50px rgba(4,10,30,.35); padding: 20px;
  animation: float 6s ease-in-out infinite;
}
.oc-title { font-size: 12px; font-weight: 700; color: var(--ink-3); margin-bottom: 10px; letter-spacing: .3px; }
.oc-opt {
  display: flex; align-items: center; gap: 9px;
  padding: 9px 12px; border-radius: var(--r);
  border: 1.5px solid var(--border); margin-bottom: 8px;
  font-size: 13px; font-weight: 600; color: var(--ink-2);
}
.oc-opt.active { border-color: var(--terra); background: var(--terra-soft); color: var(--ink); }
.oc-icon { width: 24px; height: 24px; border-radius: 8px; background: var(--cream-2); display: flex; align-items: center; justify-content: center; }
.oc-check { margin-left: auto; color: var(--terra); display: inline-flex; }
.oc-check svg { width: 14px; height: 14px; }
.oc-mail {
  padding: 10px 12px; border-radius: var(--r);
  background: var(--cream-2); font-size: 12.5px; font-weight: 600; color: var(--ink-2);
  margin-bottom: 16px;
}
.oc-btn { width: 100%; justify-content: center; font-size: 13.5px; }

.notify-card {
  position: absolute; right: 0; top: 96px; z-index: 2;
  width: 300px; background: white;
  border: 1px solid var(--border); border-radius: var(--r-xl);
  box-shadow: 0 24px 60px rgba(4,10,30,.4); overflow: hidden;
  animation: float 5s ease-in-out infinite .9s;
}
.nc-head {
  display: flex; justify-content: space-between; align-items: center;
  padding: 14px 18px; background: var(--cream);
  border-bottom: 1px solid var(--border);
  font-size: 12px; font-weight: 700; color: var(--ink-3);
}
.nc-row {
  display: flex; align-items: center; gap: 11px;
  padding: 13px 18px; border-bottom: 1px solid var(--border);
  animation: slideRight .5s var(--ease) both;
}
.nc-row:last-child { border-bottom: none; }
.nc-icon { width: 34px; height: 34px; border-radius: 10px; background: var(--cream-2); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
.nc-body { flex: 1; min-width: 0; }
.nc-name { font-size: 13px; font-weight: 700; color: var(--ink); }
.nc-desc { font-size: 11.5px; color: var(--ink-4); margin-top: 1px; }
.nc-time { font-size: 10.5px; color: var(--ink-4); flex-shrink: 0; }

/* brand strip */
.brand-strip { max-width: 1160px; margin: 56px auto 0; padding: 0 32px; text-align: center; }
.brand-strip p { font-size: 13.5px; color: var(--ink-3); margin-bottom: 18px; }
.brand-strip b { color: var(--ink); }
.brand-marquee { overflow: hidden; margin-bottom: 12px; -webkit-mask-image: linear-gradient(90deg, transparent, #000 8%, #000 92%, transparent); mask-image: linear-gradient(90deg, transparent, #000 8%, #000 92%, transparent); }
.brand-track { display: flex; gap: 12px; width: max-content; }
.brand-track.scroll { animation: brand-scroll 60s linear infinite; }
.brand-marquee.static { -webkit-mask-image: none; mask-image: none; }
.brand-marquee.static .brand-track { width: auto; flex-wrap: wrap; justify-content: center; }
.brand-marquee:hover .brand-track { animation-play-state: paused; }
@keyframes brand-scroll { to { transform: translateX(-50%); } }
.brand-item {
  display: inline-flex; align-items: center; gap: 8px;
  padding: 8px 16px; border-radius: 999px;
  background: white; border: 1px solid var(--border);
  font-size: 13px; font-weight: 600; color: var(--ink-2);
}
.brand-strip small { font-size: 11px; color: var(--ink-4); }

/* ── SECTION heads ── */
.eyebrow {
  display: inline-block; font-size: 12px; font-weight: 700;
  letter-spacing: 1.5px; text-transform: uppercase;
  color: var(--terra); margin-bottom: 14px;
}
.sec-head { max-width: 620px; margin: 0 auto 56px; text-align: center; }
.sec-h2 {
  font-size: clamp(26px, 3vw, 38px); font-weight: 800;
  letter-spacing: -.4px; line-height: 1.2; color: var(--ink);
}
.sec-sub { font-size: 15.5px; color: var(--ink-3); line-height: 1.85; margin-top: 16px; }

/* ── SERVICES table ── */
.svc-table {
  max-width: 860px; margin: 0 auto;
  background: white; border: 1px solid var(--border);
  border-radius: var(--r-l); overflow: hidden; box-shadow: var(--sh1);
}
.svc-thead, .svc-row {
  display: grid; grid-template-columns: 1.4fr 1fr .6fr 100px;
  gap: 16px; align-items: center; padding: 13px 22px;
}
.svc-thead {
  background: var(--cream-2); border-bottom: 1px solid var(--border);
  font-size: 12px; font-weight: 700; color: var(--ink-3);
}
.svc-row {
  border-bottom: 1px solid var(--border);
  transition: var(--t); animation: fadeInUp .5s var(--ease) both;
}
.svc-row:last-child { border-bottom: none; }
.svc-row:hover { background: var(--cream); }
.svc-cell-name { display: flex; align-items: center; gap: 12px; }
.svc-icon { width: 36px; height: 36px; border-radius: 10px; background: var(--cream-2); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
.svc-name { font-size: 14.5px; font-weight: 700; color: var(--ink); }
.svc-sold { font-size: 13px; color: var(--ink-3); font-variant-numeric: tabular-nums; }
.svc-stock {
  font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 999px;
  background: var(--sage-soft); color: var(--sage); justify-self: start;
}
.svc-stock.low { background: rgba(232,164,23,.14); color: #c98c10; }
.svc-btn { font-size: 13px; padding: 9px 18px; justify-self: end; }

/* ── PRICE ── */
.price-card {
  position: relative; max-width: 880px; margin: 0 auto;
  display: grid; grid-template-columns: 1fr 1fr;
  background: white; border: 1px solid var(--border);
  border-radius: var(--r-2xl); overflow: hidden; box-shadow: var(--sh2);
  animation: fadeInUp .5s var(--ease) both;
}
.pc-side {
  position: relative; padding: 46px 36px; text-align: center;
  display: flex; flex-direction: column; align-items: center; justify-content: center;
}
.pc-market { background: var(--cream-2); }
.pc-ours { background: linear-gradient(160deg, var(--terra) 0%, var(--terra-2) 100%); }
.pc-label { font-size: 13px; font-weight: 700; letter-spacing: .5px; }
.pc-market .pc-label { color: var(--ink-3); }
.pc-ours .pc-label { color: rgba(255,255,255,.85); }
.pc-price { font-size: clamp(40px, 4.4vw, 54px); font-weight: 800; line-height: 1.1; margin: 14px 0 12px; font-variant-numeric: tabular-nums; }
.pc-market .pc-price { color: var(--ink-4); }
.pc-market .pc-price s { text-decoration-thickness: 3px; }
.pc-ours .pc-price { color: white; }
.pc-unit { font-size: 15px; font-weight: 600; margin-left: 4px; }
.pc-desc { font-size: 13px; line-height: 1.8; max-width: 250px; }
.pc-market .pc-desc { color: var(--ink-3); }
.pc-ours .pc-desc { color: rgba(255,255,255,.85); }
.pc-vs {
  position: absolute; left: 50%; top: 50%; transform: translate(-50%,-50%); z-index: 2;
  width: 48px; height: 48px; border-radius: 50%;
  background: white; border: 1px solid var(--border); box-shadow: var(--sh2);
  display: flex; align-items: center; justify-content: center;
  font-size: 13px; font-weight: 800; color: var(--ink-3); letter-spacing: .5px;
}
.pc-save {
  position: absolute; top: 18px; right: 18px;
  background: white; color: var(--terra-2);
  font-size: 11.5px; font-weight: 800; padding: 5px 13px; border-radius: 999px;
}
.pc-btn {
  margin-top: 22px; background: white; color: var(--terra-2);
  font-weight: 700; box-shadow: 0 6px 18px rgba(0,0,0,.15);
}
.pc-btn:hover { background: #eef2ff; transform: translateY(-1px); }

/* ── PAIN cards ── */
.pain-grid {
  max-width: 1080px; margin: 0 auto;
  display: grid; grid-template-columns: repeat(3, 1fr); gap: 18px;
}
.pain-card {
  background: white; border: 1px solid var(--border);
  border-radius: var(--r-xl); padding: 30px 26px;
  transition: var(--t); animation: fadeInUp .5s var(--ease) both;
}
.pain-card:hover { transform: translateY(-3px); box-shadow: var(--sh2); }
.pain-card { border-left: 3px solid var(--terra); }
.pain-h { font-size: 16.5px; font-weight: 700; color: var(--ink); margin-bottom: 10px; }
.pain-p { font-size: 13.5px; color: var(--ink-3); line-height: 1.85; }

/* ── FEATURES (editorial 2-col) ── */
.feat-layout {
  max-width: 1080px; margin: 0 auto;
  display: grid; grid-template-columns: .8fr 1.2fr; gap: 56px; align-items: start;
}
.feat-aside { position: sticky; top: 96px; text-align: left; }
.feat-aside .sec-h2 { text-align: left; }
.feat-aside .sec-sub { text-align: left; }
.feat-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 16px; }
.feat-card {
  background: var(--cream-2);
  border: 1px solid transparent; border-radius: var(--r-xl);
  padding: 30px 28px; transition: var(--t);
  animation: fadeInUp .55s var(--ease) both;
}
.feat-card:hover {
  background: white; border-color: var(--border);
  transform: translateY(-3px); box-shadow: var(--sh2);
}
.fc-num {
  font-size: 13px; font-weight: 800; color: var(--terra);
  letter-spacing: 1px; margin-bottom: 16px;
}
.fc-h { font-size: 18px; font-weight: 700; color: var(--ink); margin-bottom: 10px; }
.fc-p { font-size: 13.5px; color: var(--ink-3); line-height: 1.85; }

/* ── HOW (connected flow) ── */
.how-steps {
  position: relative;
  display: grid; grid-template-columns: repeat(3, 1fr); gap: 24px;
  max-width: 960px; margin: 0 auto;
}
.how-line {
  position: absolute; top: 34px; left: 12%; right: 12%; height: 2px;
  background: repeating-linear-gradient(90deg, var(--border-2) 0 6px, transparent 6px 12px);
  z-index: 0;
}
.hs-item { position: relative; z-index: 1; text-align: center; padding: 0 12px; }
.hs-badge {
  width: 68px; height: 68px; margin: 0 auto 22px;
  border-radius: 50%; background: var(--cream);
  border: 2px solid var(--terra);
  display: flex; align-items: center; justify-content: center;
  font-weight: 800; font-size: 20px; color: var(--terra);
  box-shadow: 0 0 0 6px var(--cream);
}
.hs-h { font-size: 18px; font-weight: 700; color: var(--ink); margin-bottom: 10px; }
.hs-p { font-size: 13.5px; color: var(--ink-3); line-height: 1.85; max-width: 260px; margin: 0 auto; }

/* ── REVIEWS ── */
.rev-grid {
  max-width: 1080px; margin: 0 auto;
  display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px;
}
.rev-card {
  background: white; border: 1px solid var(--border);
  border-radius: var(--r-xl); padding: 26px 24px;
  transition: var(--t); animation: fadeInUp .5s var(--ease) both;
  display: flex; flex-direction: column;
}
.rev-card:hover { transform: translateY(-3px); box-shadow: var(--sh2); }
.rev-stars { color: var(--gold); display: flex; gap: 3px; margin-bottom: 14px; }
.rev-star { width: 13px; height: 13px; }
.rev-text { font-size: 13.5px; color: var(--ink-2); line-height: 1.9; flex: 1; margin-bottom: 18px; }
.rev-user { display: flex; align-items: center; gap: 10px; }
.rev-avatar {
  width: 32px; height: 32px; border-radius: 50%;
  display: flex; align-items: center; justify-content: center;
  font-size: 13px; font-weight: 700; color: var(--ink-2);
}
.rev-name { font-size: 13px; font-weight: 700; color: var(--ink); }

/* ── FAQ ── */
.faq-list { max-width: 720px; margin: 0 auto; display: flex; flex-direction: column; gap: 12px; }
.faq {
  background: var(--cream-2); border: 1px solid transparent;
  border-radius: var(--r-l); overflow: hidden; transition: var(--t);
}
.faq[open] { background: white; border-color: var(--border); box-shadow: var(--sh1); }
.faq summary {
  display: flex; justify-content: space-between; align-items: center; gap: 14px;
  padding: 19px 24px; cursor: pointer; list-style: none;
  font-size: 15px; font-weight: 600; color: var(--ink);
  transition: var(--t);
}
.faq summary::-webkit-details-marker { display: none; }
.faq-mark { color: var(--terra); display: inline-flex; transition: transform .2s ease; flex-shrink: 0; }
.faq-mark svg { width: 16px; height: 16px; }
.faq[open] .faq-mark { transform: rotate(45deg); }
.faq p { padding: 0 24px 22px; font-size: 14px; color: var(--ink-3); line-height: 1.9; }

/* ── CTA ── */
.cta-wrap {
  margin: 40px auto 96px; max-width: 1096px;
  padding: 0 32px;
}
.cta-inner {
  position: relative; overflow: hidden;
  background: linear-gradient(160deg, var(--terra) 0%, var(--terra-2) 100%);
  border-radius: var(--r-2xl);
  text-align: center; padding: 82px 32px;
}
.cta-h2 {
  font-size: clamp(26px, 3.2vw, 40px); font-weight: 800;
  letter-spacing: -.4px; color: white; margin-bottom: 16px;
}
.cta-h2 em { color: #dbe4ff; }
.cta-note { font-size: 15px; color: rgba(255,255,255,.82); margin-bottom: 34px; }
.cta-btns { display: flex; justify-content: center; gap: 12px; }
.btn-cta { background: white; color: var(--terra-2); }
.btn-cta:hover { background: #eef2ff; transform: translateY(-1px); box-shadow: 0 10px 30px rgba(0,0,0,.18); }

/* responsive */
@media (max-width: 900px) {
  .hero-inner { grid-template-columns: 1fr; gap: 48px; }
  .hero-left { align-items: center; text-align: center; }
  .hero-sub { max-width: 560px; }
  .hero-trust { justify-content: center; }
  .hero-visual { min-height: 500px; }
  .feat-layout { grid-template-columns: 1fr; gap: 36px; }
  .feat-aside { position: static; text-align: center; }
  .feat-aside .sec-h2, .feat-aside .sec-sub { text-align: center; }
  .feat-grid { grid-template-columns: 1fr 1fr; }
  .how-steps { grid-template-columns: 1fr; }
  .how-line { display: none; }
  .rev-grid { grid-template-columns: 1fr; }
  .hero-stats { grid-template-columns: repeat(2, 1fr); }
  .hero-stats .stat:nth-child(odd) { border-left: none; }
  .hero-stats .stat { border-top: 1px solid rgba(255,255,255,.08); }
  .pain-grid { grid-template-columns: 1fr; }
  .price-card { grid-template-columns: 1fr; }
  .pc-save { top: 14px; right: 14px; }
  .hero { padding-top: calc(var(--nav-h) + 8px); }
  .hero-panel { border-radius: var(--r-xl); padding-top: 48px; }
  .hero-inner { padding: 0 28px; }
  .svc-sold { display: none; }
  .svc-thead, .svc-row { grid-template-columns: 1.2fr .6fr 100px; }
}
@media (max-width: 560px) {
  .feat-grid { grid-template-columns: 1fr; }
  .order-card { position: static; width: 100%; max-width: 320px; margin: 0 auto; }
  .notify-card { display: none; }
  .hero-visual { min-height: auto; }
}
</style>

