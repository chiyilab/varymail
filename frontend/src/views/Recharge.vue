<template>
  <section class="page">
    <div class="page-inner">

      <!-- 顶部 Hero 横幅 -->
      <div class="rc-hero animate-in">
        <div class="hero-deco hd-1"></div>
        <div class="hero-deco hd-2"></div>
        <div class="hero-deco hd-3"></div>
        <div class="hero-left">
          <div class="hero-eyebrow"><SparklesOutline class="he-ic" />余额充值 · Balance Top-up</div>
          <h1 class="hero-title">在线充值</h1>
          <p class="hero-sub">充值余额用于购买邮箱取件权，支付成功即时到账</p>
          <div class="hero-chips">
            <span class="h-chip"><FlashOutline class="hc-ic" />即时到账</span>
            <span class="h-chip"><ShieldCheckmarkOutline class="hc-ic" />安全支付</span>
            <span class="h-chip"><TimeOutline class="hc-ic" />7×24 可用</span>
          </div>
        </div>
        <div class="hero-right">
          <div class="hero-icon-ring">
            <WalletOutline class="hero-wallet" />
          </div>
        </div>
      </div>

      <div class="rc-layout">
        <!-- 左：充值面板 -->
        <div class="rc-card card-w animate-in" style="animation-delay:.06s">
          <div class="rc-sec-title">
            <span class="rc-sec-dot"></span>选择金额
          </div>
          <div class="amount-grid">
            <button
              class="amount-item"
              v-for="a in AMOUNTS"
              :key="a"
              :class="{ active: !custom && amount === a }"
              @click="pick(a)"
            >
              <span class="am-hot" v-if="a === HOT">推荐</span>
              <span class="am-val"><i class="am-cny">¥</i>{{ a }}</span>
              <span class="am-tick"></span>
            </button>
            <div class="amount-item custom" :class="{ active: custom }" @click="customFocus">
              <input
                ref="customInput"
                class="custom-input"
                type="number"
                :min="minAmount"
                step="0.01"
                v-model.number="customAmount"
                placeholder="自定义"
                @focus="custom = true"
                @input="customAmount = moneyInput($event)"
              />
              <span class="am-sub">最低 ¥{{ minAmount.toFixed(2) }}</span>
              <span class="am-tick"></span>
            </div>
          </div>

          <div class="rc-sec-title" style="margin-top:28px">
            <span class="rc-sec-dot"></span>支付方式
          </div>
          <div class="pay-grid">
            <button
              class="pay-item"
              v-if="site.config.payWechat !== false"
              :class="{ active: payType === 'wechat' }"
              @click="payType = 'wechat'"
            >
              <span class="pay-ic"><img :src="wechatIcon" width="20" height="20" alt="" /></span>
              <span class="pay-name">微信支付</span>
            </button>
            <button
              class="pay-item"
              v-if="site.config.payAlipay !== false"
              :class="{ active: payType === 'alipay' }"
              @click="payType = 'alipay'"
            >
              <span class="pay-ic"><img :src="alipayIcon" width="20" height="20" alt="" /></span>
              <span class="pay-name">支付宝</span>
            </button>
          </div>

          <div class="rc-summary">
            <div class="rs-left">
              <div class="rs-label">支付金额</div>
              <div class="rs-note">扫码支付 · 即时到账</div>
            </div>
            <div class="rs-amount"><span class="rs-cny">¥</span>{{ finalAmount.toFixed(2) }}</div>
          </div>

          <button class="rc-submit" :disabled="paying" @click="submit">
            {{ paying ? '正在拉起支付…' : '立即充值' }}
            <ArrowForwardOutline v-if="!paying" class="rs-ic" />
          </button>
          <p class="rc-hint">
            <ShieldCheckmarkOutline class="rh-ic" />
            点击「立即充值」弹出{{ payType === 'wechat' ? '微信' : '支付宝' }}支付二维码，扫码支付成功后余额自动到账。
          </p>
        </div>

        <!-- 右：余额与记录 -->
        <div class="rc-side">
          <div class="balance-card animate-in" style="animation-delay:.1s">
            <div class="bc-deco bc-d1"></div>
            <div class="bc-deco bc-d2"></div>
            <div class="bc-top">
              <span class="bc-label">账户余额</span>
              <WalletOutline class="bc-wallet" />
            </div>
            <div class="bc-balance"><span class="bc-cny">¥</span>{{ balance.toFixed(2) }}</div>
            <div class="bc-foot">
              <span class="bc-chip"></span>
              <span class="bc-sub">可用于购买取件权</span>
            </div>
          </div>

          <div class="rc-card card-w animate-in" style="animation-delay:.14s">
            <div class="rec-head">
              <span class="rc-sec-title" style="margin-bottom:0">
                <span class="rc-sec-dot"></span>最近充值记录
              </span>
              <router-link class="rec-more" to="/orders">
                查看更多
                <ChevronForwardOutline class="rec-more-ic" />
              </router-link>
            </div>
            <div class="rec-list">
              <div class="rec-row" v-for="r in records" :key="r.id">
                <div>
                  <div class="rec-id">{{ r.id }}</div>
                  <div class="rec-time">{{ r.created_at }}</div>
                </div>
                <div class="rec-right">
                  <div class="rec-amount">¥{{ (r.amount ?? 0).toFixed(2) }}</div>
                  <span class="rec-status" :class="r.status"><i class="rec-dot"></i>{{ statusText(r.status) }}</span>
                </div>
              </div>
              <div class="rec-empty" v-if="!records.length">
                <ReceiptOutline class="re-ic" />
                <div>暂无充值记录</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 扫码支付弹窗 -->
    <PayModal :order="payOrder" @close="onPayClose" @paid="onPaid" @cancelled="onPayClose" />
  </section>
</template>

<script setup>
import { ref, computed, onMounted, watchEffect } from 'vue'
import {
  ChevronForwardOutline, WalletOutline, FlashOutline,
  ShieldCheckmarkOutline, TimeOutline, SparklesOutline,
  ArrowForwardOutline, ReceiptOutline,
} from '@vicons/ionicons5'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import { orderApi } from '@/api/order'
import { payApi } from '@/api/pay'
import PayModal from '@/components/PayModal.vue'
import message from '@/utils/message'
import { trimMoney, moneyInput } from '@/utils/money'
import wechatIcon from '@/assets/wechat.svg'
import alipayIcon from '@/assets/alipay.svg'

const AMOUNTS = [10, 20, 50, 100, 200]
const HOT = 50
const REC_LIMIT = 4

const auth = useAuthStore()
const site = useSiteStore()

const amount = ref(10)
const custom = ref(false)
const customAmount = ref(null)
const customInput = ref(null)
const payType = ref('wechat')
const paying = ref(false)

// 默认选中第一个可用的支付方式；当前选中项被停用时自动切换
watchEffect(() => {
  const wx = site.config.payWechat !== false
  const ali = site.config.payAlipay !== false
  if (payType.value === 'wechat' && !wx && ali) payType.value = 'alipay'
  else if (payType.value === 'alipay' && !ali && wx) payType.value = 'wechat'
})
const payOrder = ref(null)

const minAmount = computed(() => {
  const m = Number(site.config.payMinAmount)
  return m >= 0.01 ? m : 0.01
})
const balance = computed(() => auth.user?.recharged ?? 0)
const finalAmount = computed(() => custom.value ? trimMoney(customAmount.value) : amount.value)

const records = ref([])
async function loadRecords() {
  try {
    const res = await orderApi.my({ page: 1, pageSize: REC_LIMIT })
    records.value = res.data?.items || []
  } catch {
    records.value = []
  }
}

function statusText(v) { return v === 'paid' ? '已到账' : v === 'pending' ? '待支付' : '已取消' }

function pick(a) {
  custom.value = false
  amount.value = a
}
function customFocus() {
  custom.value = true
  customInput.value?.focus()
}

/* 下单并弹出扫码支付窗口 */
async function submit() {
  if (finalAmount.value < minAmount.value) {
    message.error(`充值金额不可以小于 ¥${minAmount.value.toFixed(2)}`)
    return
  }
  if (paying.value) return
  paying.value = true
  try {
    const res = await payApi.create({
      amount: finalAmount.value,
      channel: payType.value === 'wechat' ? 'wxpay' : 'alipay',
    })
    payOrder.value = res.data
    loadRecords()
  } catch (e) {
    paying.value = false
    message.error(e.response?.data?.message || '发起支付失败，请稍后重试')
  }
}

function onPaid() {
  payOrder.value = null
  paying.value = false
  auth.fetchMe()
  loadRecords()
}

function onPayClose() {
  payOrder.value = null
  paying.value = false
  loadRecords()
}

onMounted(() => {
  auth.fetchMe()
  if (!site.loaded) site.fetchConfig()
  loadRecords()
})
</script>

<style scoped>
.page { padding-top: calc(var(--nav-h) + 36px); padding-bottom: 96px; }
.page-inner { max-width: 1000px; margin: 0 auto; padding: 0 32px; }

.card-w { background: white; border: 1px solid var(--border); border-radius: var(--r-xl); box-shadow: var(--sh1); }

/* ─── Hero 横幅 ─── */
.rc-hero {
  position: relative; overflow: hidden;
  display: flex; justify-content: space-between; align-items: center; gap: 24px;
  padding: 36px 40px; margin-bottom: 22px;
  background: linear-gradient(115deg, #1e3cc0 0%, #2b50e0 52%, #5f7cf0 100%);
  border-radius: var(--r-2xl);
  box-shadow: 0 18px 44px rgba(43, 80, 224, .32);
  color: white;
}
.hero-deco { position: absolute; border-radius: 50%; pointer-events: none; }
.hd-1 {
  width: 320px; height: 320px; top: -160px; right: -70px;
  background: radial-gradient(circle, rgba(255,255,255,.2) 0%, rgba(255,255,255,0) 68%);
}
.hd-2 {
  width: 220px; height: 220px; bottom: -120px; left: 26%;
  background: radial-gradient(circle, rgba(255,255,255,.13) 0%, rgba(255,255,255,0) 70%);
}
.hd-3 {
  width: 130px; height: 130px; top: -50px; left: -40px;
  background: radial-gradient(circle, rgba(255,255,255,.16) 0%, rgba(255,255,255,0) 70%);
}
.hero-left { position: relative; z-index: 1; }
.hero-eyebrow {
  display: inline-flex; align-items: center; gap: 6px;
  font-size: 11.5px; font-weight: 700; letter-spacing: 1.4px; text-transform: uppercase;
  color: rgba(255,255,255,.85);
  background: rgba(255,255,255,.14); border: 1px solid rgba(255,255,255,.22);
  padding: 5px 12px; border-radius: 999px; margin-bottom: 14px;
  backdrop-filter: blur(6px);
}
.he-ic { width: 13px; height: 13px; }
.hero-title { font-size: clamp(26px, 3vw, 32px); font-weight: 800; letter-spacing: -.5px; margin-bottom: 8px; }
.hero-sub { font-size: 14px; color: rgba(255,255,255,.78); margin-bottom: 18px; }
.hero-chips { display: flex; gap: 8px; flex-wrap: wrap; }
.h-chip {
  display: inline-flex; align-items: center; gap: 5px;
  font-size: 12px; font-weight: 600; color: white;
  background: rgba(255,255,255,.13); border: 1px solid rgba(255,255,255,.2);
  padding: 6px 12px; border-radius: 999px;
  backdrop-filter: blur(6px);
}
.hc-ic { width: 13px; height: 13px; }
.hero-right { position: relative; z-index: 1; flex-shrink: 0; }
.hero-icon-ring {
  width: 92px; height: 92px; border-radius: 28px;
  background: rgba(255,255,255,.14); border: 1px solid rgba(255,255,255,.26);
  display: flex; align-items: center; justify-content: center;
  backdrop-filter: blur(8px);
  box-shadow: inset 0 1px 0 rgba(255,255,255,.28);
  animation: float 4.5s ease-in-out infinite;
}
.hero-wallet { width: 44px; height: 44px; color: white; }

/* ─── 布局 ─── */
.rc-layout { display: grid; grid-template-columns: 1fr 320px; gap: 20px; align-items: start; }
.rc-card { padding: 26px; }
.rc-side { display: flex; flex-direction: column; gap: 20px; }

.rc-sec-title {
  display: flex; align-items: center; gap: 8px;
  font-size: 14px; font-weight: 800; color: var(--ink); margin-bottom: 14px;
}
.rc-sec-dot {
  width: 4px; height: 15px; border-radius: 2px;
  background: linear-gradient(180deg, var(--terra), var(--terra-light));
}

/* ─── 金额选择 ─── */
.amount-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
.amount-item {
  position: relative;
  display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 3px;
  min-height: 68px; padding: 15px 8px;
  border: 1.5px solid var(--border); border-radius: var(--r-l);
  background: white; cursor: pointer; transition: var(--t);
  font-family: 'DM Sans', sans-serif; overflow: visible;
}
.amount-item:hover {
  border-color: rgba(43,80,224,.45); transform: translateY(-2px);
  box-shadow: var(--sh2);
}
.amount-item.active {
  border-color: transparent;
  background: linear-gradient(135deg, var(--terra) 0%, var(--terra-light) 100%);
  box-shadow: 0 10px 24px rgba(43,80,224,.38);
  transform: translateY(-2px);
}
.amount-item:active { transform: translateY(0) scale(.98); }

.am-val { font-size: 19px; font-weight: 800; color: var(--ink); letter-spacing: -.3px; }
.am-cny { font-style: normal; font-size: 12px; font-weight: 700; margin-right: 2px; opacity: .55; }
.amount-item.active .am-val { color: white; }
.amount-item.active .am-cny { opacity: .8; }
.am-sub { font-size: 11.5px; color: var(--ink-4); }
.amount-item.active .am-sub { color: rgba(255,255,255,.72); }

/* 选中角标 ✓ */
.am-tick {
  position: absolute; top: -7px; right: -7px; width: 19px; height: 19px;
  border-radius: 50%; background: white;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%232b50e0' stroke-width='4.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M5 13l4 4 10-10'/%3E%3C/svg%3E");
  background-size: 10px 10px; background-position: center; background-repeat: no-repeat;
  box-shadow: 0 2px 6px rgba(16,24,40,.22);
  opacity: 0; transform: scale(.4); transition: var(--t);
}
.amount-item.active .am-tick { opacity: 1; transform: scale(1); }

/* 推荐角标 */
.am-hot {
  position: absolute; top: -9px; left: 10px;
  font-size: 10px; font-weight: 800; letter-spacing: .5px; line-height: 1;
  color: white; background: linear-gradient(120deg, #f7b733, #fc4a1a);
  padding: 4px 8px; border-radius: 999px;
  box-shadow: 0 3px 8px rgba(252,74,26,.35);
}
.amount-item.active .am-hot { box-shadow: 0 3px 8px rgba(0,0,0,.25); }

.amount-item.custom { cursor: text; }
.amount-item.custom.active .custom-input { color: white; }
.amount-item.custom.active .custom-input::placeholder { color: rgba(255,255,255,.65); }
.custom-input {
  width: 100%; border: none; outline: none; background: transparent; text-align: center;
  font-size: 17px; font-weight: 800; color: var(--ink); font-family: 'DM Sans', sans-serif;
}
.custom-input::placeholder { color: var(--ink-4); font-weight: 600; }
.custom-input::-webkit-outer-spin-button, .custom-input::-webkit-inner-spin-button { -webkit-appearance: none; }

/* ─── 支付方式 ─── */
.pay-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.pay-item {
  position: relative; display: flex; align-items: center; justify-content: center; gap: 10px;
  padding: 14px; border: 1.5px solid var(--border); border-radius: var(--r-l);
  background: white; cursor: pointer; transition: var(--t);
  font-size: 14px; font-weight: 600; color: var(--ink); font-family: 'DM Sans', sans-serif;
}
.pay-ic {
  width: 32px; height: 32px; border-radius: 9px;
  background: var(--cream-2); border: 1px solid var(--border);
  display: flex; align-items: center; justify-content: center; transition: var(--t);
}
.pay-item:hover { border-color: rgba(43,80,224,.45); transform: translateY(-1px); box-shadow: var(--sh1); }
.pay-item.active {
  border-color: var(--terra);
  background: color-mix(in srgb, var(--terra) 6%, white);
  font-weight: 700;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--terra) 13%, transparent);
}
.pay-item.active .pay-ic { background: white; border-color: rgba(43,80,224,.25); }
.pay-item.active::after {
  content: ''; position: absolute; top: -7px; right: -7px; width: 19px; height: 19px;
  border-radius: 50%; background: var(--terra);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='white' stroke-width='4.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M5 13l4 4 10-10'/%3E%3C/svg%3E");
  background-size: 10px 10px; background-position: center; background-repeat: no-repeat;
  box-shadow: 0 2px 6px rgba(43,80,224,.4);
}

/* ─── 汇总 & 提交 ─── */
.rc-summary {
  margin-top: 26px; padding: 16px 20px;
  background: linear-gradient(120deg, var(--cream-2) 0%, #eef2fd 100%);
  border: 1px solid rgba(43,80,224,.1);
  border-radius: var(--r-l);
  display: flex; justify-content: space-between; align-items: center;
}
.rs-label { font-size: 13px; font-weight: 700; color: var(--ink-2); }
.rs-note { font-size: 11.5px; color: var(--ink-4); margin-top: 3px; }
.rs-amount {
  font-size: 26px; font-weight: 800; letter-spacing: -.5px;
  font-variant-numeric: tabular-nums;
  background: linear-gradient(120deg, var(--terra), var(--terra-light));
  -webkit-background-clip: text; background-clip: text; -webkit-text-fill-color: transparent;
}
.rs-cny { font-size: 15px; margin-right: 2px; }

.rc-submit {
  width: 100%; margin-top: 18px; padding: 15px 20px;
  display: inline-flex; align-items: center; justify-content: center; gap: 8px;
  border: none; border-radius: 999px; cursor: pointer;
  background: linear-gradient(120deg, var(--terra) 0%, var(--terra-light) 100%);
  color: white; font-size: 15px; font-weight: 700; font-family: 'DM Sans', sans-serif;
  box-shadow: 0 10px 26px rgba(43,80,224,.38);
  transition: var(--t);
}
.rc-submit:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 14px 34px rgba(43,80,224,.45);
}
.rc-submit:active:not(:disabled) { transform: translateY(0); }
.rc-submit:disabled { opacity: .65; cursor: not-allowed; }
.rs-ic { width: 16px; height: 16px; }

.rc-hint {
  display: flex; align-items: flex-start; gap: 6px;
  font-size: 12px; color: var(--ink-4); margin-top: 14px; line-height: 1.7;
}
.rh-ic { width: 14px; height: 14px; flex-shrink: 0; margin-top: 2px; color: var(--sage); }

/* ─── 余额卡（银行卡质感） ─── */
.balance-card {
  position: relative; overflow: hidden;
  padding: 24px 26px; border-radius: var(--r-xl); color: white;
  background: linear-gradient(125deg, #1e3cc0 0%, #2b50e0 48%, #6a84f5 100%);
  box-shadow: 0 16px 38px rgba(43,80,224,.32);
}
.balance-card::before {
  content: ''; position: absolute; inset: 0;
  background: linear-gradient(105deg, rgba(255,255,255,0) 30%, rgba(255,255,255,.12) 48%, rgba(255,255,255,0) 62%);
  pointer-events: none;
}
.bc-deco { position: absolute; border-radius: 50%; pointer-events: none; }
.bc-d1 {
  width: 190px; height: 190px; top: -90px; right: -60px;
  background: radial-gradient(circle, rgba(255,255,255,.22) 0%, rgba(255,255,255,0) 68%);
}
.bc-d2 {
  width: 130px; height: 130px; bottom: -70px; left: -30px;
  background: radial-gradient(circle, rgba(255,255,255,.14) 0%, rgba(255,255,255,0) 70%);
}
.bc-top {
  position: relative; z-index: 1;
  display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px;
}
.bc-label { font-size: 12px; font-weight: 600; letter-spacing: 1.2px; color: rgba(255,255,255,.78); text-transform: uppercase; }
.bc-wallet { width: 22px; height: 22px; color: rgba(255,255,255,.75); }
.bc-balance {
  position: relative; z-index: 1;
  font-size: 36px; font-weight: 800; letter-spacing: -1px;
  font-variant-numeric: tabular-nums; line-height: 1.15;
  text-shadow: 0 2px 10px rgba(0,0,0,.14);
}
.bc-cny { font-size: 19px; font-weight: 700; margin-right: 3px; opacity: .85; }
.bc-foot { position: relative; z-index: 1; display: flex; align-items: center; gap: 9px; margin-top: 12px; }
.bc-chip {
  width: 26px; height: 19px; border-radius: 5px;
  background: linear-gradient(135deg, rgba(255,255,255,.85), rgba(255,255,255,.45));
  box-shadow: inset 0 0 0 1px rgba(255,255,255,.5);
}
.bc-sub { font-size: 12px; color: rgba(255,255,255,.72); }

/* ─── 充值记录 ─── */
.rec-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
.rec-more {
  display: inline-flex; align-items: center; gap: 2px;
  font-size: 13px; font-weight: 700; color: var(--terra); text-decoration: none;
  transition: var(--t);
}
.rec-more:hover { opacity: .75; }
.rec-more-ic { width: 14px; height: 14px; }

.rec-list { display: flex; flex-direction: column; }
.rec-row {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  padding: 12px 0; border-bottom: 1px solid var(--border);
}
.rec-row:last-child { border-bottom: none; }
.rec-id { font-size: 12.5px; font-weight: 600; font-family: ui-monospace, monospace; color: var(--ink); }
.rec-time { font-size: 11.5px; color: var(--ink-4); margin-top: 2px; font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.rec-right { display: flex; flex-direction: column; align-items: flex-end; gap: 5px; }
.rec-amount { font-size: 13.5px; font-weight: 800; color: var(--ink); font-variant-numeric: tabular-nums; }

.rec-status {
  display: inline-flex; align-items: center; gap: 5px;
  font-size: 11px; font-weight: 700; line-height: 1;
  padding: 4px 9px; border-radius: 999px;
}
.rec-dot { width: 5px; height: 5px; border-radius: 50%; background: currentColor; }
.rec-status.paid { color: var(--sage); background: var(--sage-soft); }
.rec-status.pending { color: #c98c10; background: rgba(232,164,23,.13); }
.rec-status.cancelled { color: #c2382a; background: rgba(194,56,42,.1); }

.rec-empty {
  display: flex; flex-direction: column; align-items: center; gap: 8px;
  font-size: 12.5px; color: var(--ink-4); padding: 24px 0 18px;
}
.re-ic { width: 30px; height: 30px; color: var(--cream-4); }

@media (max-width: 900px) {
  .rc-layout { grid-template-columns: 1fr; }
  .rc-hero { padding: 28px 26px; }
  .hero-right { display: none; }
}
</style>
