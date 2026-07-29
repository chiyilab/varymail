<template>
  <Teleport to="body">
    <Transition name="pm-fade">
      <div class="pm-mask" v-if="order" @click.self="close">
        <div class="pm-card">
          <div class="pm-head">
            <span class="pm-title">{{ isPayUrl ? '在线支付' : '扫码支付' }}</span>
            <button class="pm-x" @click="close"><CloseOutline /></button>
          </div>

          <div class="pm-body">
            <template v-if="isPayUrl">
              <div class="pm-qr-wrap">
                <span class="pm-spinner"></span>
              </div>
              <p class="pm-scan-tip">
                已在新页面打开<strong>{{ channelText }}</strong>支付，请完成支付
              </p>
              <button class="pm-open" @click="openPayUrl">未自动打开？点此打开支付页面</button>
            </template>
            <template v-else>
              <div class="pm-qr-wrap">
                <img v-if="qrUrl" :src="qrUrl" alt="支付二维码" class="pm-qr" />
                <span v-else class="pm-qr-loading">二维码生成中…</span>
              </div>
              <p class="pm-scan-tip">
                请使用<strong>{{ channelText }}</strong>扫码支付
              </p>
            </template>

            <dl class="pm-info">
              <div class="pm-row"><dt>订单号</dt><dd class="pm-mono">{{ order.id }}</dd></div>
              <div class="pm-row"><dt>支付金额</dt><dd class="pm-amount">¥{{ (order.amount ?? 0).toFixed(2) }}</dd></div>
              <div class="pm-row">
                <dt>支付剩余时间</dt>
                <dd class="pm-count" :class="{ danger: remaining <= 60 }">{{ mmss }}</dd>
              </div>
            </dl>
            <p class="pm-foot">支付成功后自动到账，请勿关闭本窗口</p>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch, onUnmounted } from 'vue'
import { CloseOutline } from '@vicons/ionicons5'
import QRCode from 'qrcode'
import { payApi } from '@/api/pay'
import message from '@/utils/message'

const props = defineProps({
  order: { type: Object, default: null }, // { id, amount, pay_channel, pay_info, expires_at, server_now }
})
const emit = defineEmits(['close', 'paid', 'cancelled'])

const qrUrl = ref('')
const remaining = ref(0)
let aborter = null
let tickTimer = null
let serverOffset = 0 // 本地时间 − 服务器时间，倒计时以服务器时间为准
let finished = false

const channelText = computed(() =>
  props.order?.pay_channel === 'alipay' ? '支付宝' : '微信'
)
// 双模式：qrcode 优先扫码，payurl 时新页面打开支付链接
const isPayUrl = computed(() => props.order?.pay_kind === 'payurl')
function openPayUrl() {
  const info = props.order?.pay_info
  if (info) window.open(info, '_blank', 'noopener')
}
const mmss = computed(() => {
  const s = Math.max(0, remaining.value)
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
})

function tick() {
  const serverNow = Date.now() / 1000 - serverOffset
  remaining.value = Math.max(0, Math.floor((props.order?.expires_at || 0) - serverNow))
}

function cleanup() {
  clearInterval(tickTimer)
  tickTimer = null
  if (aborter) {
    aborter.abort()
    aborter = null
  }
}

/* 用户手动关闭：中断长连接并停止倒计时 */
function close() {
  cleanup()
  emit('close')
}

function onPaid() {
  if (finished) return
  finished = true
  cleanup()
  message.success('支付成功')
  emit('paid')
}

function onCancelled() {
  if (finished) return
  finished = true
  cleanup()
  message.warning('订单已取消')
  emit('cancelled')
}

/* 长轮询等待支付结果：后端挂起不回复，到账回 paid、超时回 cancelled；
   异常断开时只要弹窗还开着就重新挂起 */
async function connect() {
  const orderNo = props.order.id
  aborter = new AbortController()
  while (!finished && props.order?.id === orderNo) {
    try {
      const res = await payApi.wait(orderNo, aborter.signal)
      const status = res.data?.status
      if (status === 'paid') { onPaid(); return }
      if (status === 'cancelled') { onCancelled(); return }
    } catch (e) {
      if (aborter?.signal.aborted || finished) return
      // 网络抖动：稍等重连
      await new Promise((r) => setTimeout(r, 2000))
    }
  }
}

async function renderQR() {
  qrUrl.value = ''
  const info = props.order?.pay_info
  if (!info) return
  if (isPayUrl.value) {
    openPayUrl()
    return
  }
  try {
    qrUrl.value = await QRCode.toDataURL(info, { width: 220, margin: 1 })
  } catch {
    qrUrl.value = ''
  }
}

watch(() => props.order, (o) => {
  cleanup()
  finished = false
  if (!o) return
  serverOffset = o.server_now ? Date.now() / 1000 - o.server_now : 0
  renderQR()
  connect()
  tick()
  tickTimer = setInterval(tick, 1000)
}, { immediate: true })

onUnmounted(cleanup)
</script>

<style scoped>
.pm-mask {
  position: fixed; inset: 0; z-index: 200;
  background: rgba(30, 25, 20, .45); backdrop-filter: blur(3px);
  display: flex; align-items: center; justify-content: center; padding: 20px;
}
.pm-card {
  width: 100%; max-width: 360px; background: white;
  border-radius: var(--r-l, 18px); box-shadow: 0 24px 60px rgba(0,0,0,.22);
  overflow: hidden;
}
.pm-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 16px 20px; border-bottom: 1px solid var(--border);
}
.pm-title { font-size: 15px; font-weight: 800; color: var(--ink); }
.pm-x {
  display: grid; place-items: center; width: 28px; height: 28px;
  border: none; background: transparent; border-radius: 8px; cursor: pointer;
  color: var(--ink-4); transition: var(--t);
}
.pm-x:hover { background: var(--cream-2); color: var(--ink); }
.pm-x svg { width: 18px; height: 18px; }

.pm-body { padding: 20px 24px 22px; }
.pm-qr-wrap {
  width: 228px; height: 228px; margin: 0 auto;
  border: 1px solid var(--border); border-radius: 16px;
  display: grid; place-items: center; overflow: hidden; background: white;
}
.pm-qr { width: 212px; height: 212px; border-radius: 8px; }
.pm-qr-loading { font-size: 12px; color: var(--ink-4); }
.pm-spinner {
  width: 44px; height: 44px; border-radius: 50%;
  border: 4px solid var(--border); border-top-color: var(--terra);
  animation: pm-spin 0.9s linear infinite;
}
@keyframes pm-spin { to { transform: rotate(360deg); } }
.pm-open {
  display: block; margin: 0 auto 16px; font-size: 12px; font-weight: 700;
  color: var(--terra); background: transparent; border: 1px solid var(--terra);
  border-radius: 999px; padding: 5px 14px; cursor: pointer; transition: var(--t);
  font-family: inherit;
}
.pm-open:hover { background: var(--terra); color: white; }
.pm-scan-tip { text-align: center; font-size: 12.5px; color: var(--ink-3); margin: 12px 0 16px; }
.pm-scan-tip strong { color: var(--ink); }

.pm-info { display: flex; flex-direction: column; gap: 8px; }
.pm-row { display: flex; align-items: center; justify-content: space-between; font-size: 13px; }
.pm-row dt { color: var(--ink-4); }
.pm-row dd { color: var(--ink); font-weight: 600; }
.pm-mono { font-family: ui-monospace, monospace; font-size: 12px; }
.pm-amount { font-size: 15px; font-weight: 800; }
.pm-count { font-variant-numeric: tabular-nums; font-weight: 800; }
.pm-count.danger { color: #c2382a; }

.pm-foot { text-align: center; font-size: 11.5px; color: var(--ink-4); margin-top: 14px; }

.pm-fade-enter-active, .pm-fade-leave-active { transition: opacity .18s ease; }
.pm-fade-enter-from, .pm-fade-leave-to { opacity: 0; }
</style>
