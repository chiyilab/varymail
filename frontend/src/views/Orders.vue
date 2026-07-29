<template>
  <section class="page">
    <div class="page-inner">
      <div class="page-head">
        <h1 class="page-title">订单管理</h1>
        <p class="page-desc">你的全部充值订单记录。</p>
      </div>

      <div class="o-card card-w">
        <div class="o-toolbar">
          <div class="search-wrap">
            <SearchOutline class="search-ic" />
            <input class="input search-input" v-model="keyword" placeholder="搜索订单号…" />
          </div>
          <UiSelect v-model="statusFilter" :options="[
            { label: '全部状态', value: '' },
            { label: '已到账', value: 'paid' },
            { label: '待支付', value: 'pending' },
            { label: '已取消', value: 'cancelled' },
          ]" style="width:130px" />
        </div>

        <div class="table-wrap" v-if="orders.length">
          <table class="o-tbl">
            <thead>
              <tr>
                <th>订单号</th>
                <th class="col-time">下单时间</th>
                <th class="col-time">支付时间</th>
                <th>金额</th>
                <th>充值方式</th>
                <th>状态</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="o in orders" :key="o.id">
                <td class="o-id">{{ o.id }}</td>
                <td class="col-time o-time">{{ o.created_at }}</td>
                <td class="col-time o-time">{{ o.paid_at || '-' }}</td>
                <td class="o-amount">¥{{ (o.amount ?? 0).toFixed(2) }}</td>
                <td class="o-pay">{{ methodText(o.method) }}</td>
                <td>
                  <span class="ord-badge" :class="o.status">{{ statusText(o.status) }}</span>
                </td>
                <td>
                  <button
                    v-if="o.method === 'online' && o.status === 'pending' && remainingOf(o) > 0"
                    class="ord-continue"
                    :disabled="continuing === o.id"
                    @click="continuePay(o)"
                  >{{ continuing === o.id ? '拉起中…' : mmss(remainingOf(o)) }}</button>
                  <span v-else class="ord-none">-</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="o-empty" v-else>
          <ReceiptOutline class="empty-ic" />
          <p>暂无订单，去<router-link to="/recharge" style="color:var(--terra)">充值一笔</router-link>吧</p>
        </div>

        <div class="pagination" v-if="total">
          <UiPagination v-model:page="page" :total="total" :page-size="pageSize" />
        </div>
      </div>
    </div>

    <!-- 扫码支付弹窗 -->
    <PayModal :order="payOrder" @close="onPayClose" @paid="onPayClose" @cancelled="onPayClose" />
  </section>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { SearchOutline, ReceiptOutline } from '@vicons/ionicons5'
import UiSelect from '@/components/UiSelect.vue'
import UiPagination from '@/components/UiPagination.vue'
import { orderApi } from '@/api/order'
import { payApi } from '@/api/pay'
import PayModal from '@/components/PayModal.vue'
import message from '@/utils/message'

const keyword = ref('')
const statusFilter = ref('')

// 搜索/状态过滤与分页全部走后端接口：返回 {items, total}
const orders = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
async function load() {
  try {
    const res = await orderApi.my({
      page: page.value, pageSize,
      keyword: keyword.value.trim(), status: statusFilter.value,
    })
    orders.value = res.data?.items || []
    total.value = res.data?.total || 0
    // 倒计时以服务器时间为准
    const sn = res.data?.items?.[0]?.server_now
    if (sn) serverOffset = Date.now() / 1000 - sn
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  }
}
onMounted(load)

/* 待支付订单的支付剩余时间倒计时 */
let serverOffset = 0
const nowSec = ref(Math.floor(Date.now() / 1000))
let reloading = false
const clockTimer = setInterval(async () => {
  nowSec.value = Math.floor(Date.now() / 1000)
  // 倒计时归零的待支付订单刷新为已取消
  if (!reloading && orders.value.some((o) => o.status === 'pending' && o.expires_at && remainingOf(o) === 0)) {
    reloading = true
    try { await load() } finally { reloading = false }
  }
}, 1000)
onUnmounted(() => clearInterval(clockTimer))

function remainingOf(o) {
  if (!o.expires_at) return 0
  return Math.max(0, Math.floor(o.expires_at - (nowSec.value - serverOffset)))
}
function mmss(s) {
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
}

/* 继续支付：未过期复用原二维码，已过期/取消则重新下单 */
const payOrder = ref(null)
const continuing = ref('')
async function continuePay(o) {
  continuing.value = o.id
  try {
    const res = await payApi.continue(o.id)
    payOrder.value = res.data
  } catch (e) {
    message.error(e.response?.data?.message || '发起支付失败，请稍后重试')
  } finally {
    continuing.value = ''
  }
}
function onPayClose() {
  payOrder.value = null
  load()
}

let kwTimer = null
watch(keyword, () => {
  clearTimeout(kwTimer)
  kwTimer = setTimeout(() => { page.value = 1; load() }, 300)
})
watch(statusFilter, () => { page.value = 1; load() })
watch(page, load)

function statusText(v) { return v === 'paid' ? '已支付' : v === 'pending' ? '待支付' : '已取消' }
function methodText(v) { return v === 'admin' ? '后台充值' : '在线支付' }
</script>

<style scoped>
.page { padding-top: calc(var(--nav-h) + 36px); padding-bottom: 96px; }
.page-inner { max-width: 1000px; margin: 0 auto; padding: 0 32px; }
.page-head { margin-bottom: 24px; }
.page-title { font-size: clamp(24px, 2.8vw, 30px); font-weight: 800; color: var(--ink); margin-bottom: 6px; }
.page-desc { font-size: 14px; color: var(--ink-3); }

.card-w { background: white; border: 1px solid var(--border); border-radius: var(--r-l); box-shadow: var(--sh1); }
.o-card { overflow: hidden; }

.o-toolbar { display: flex; align-items: center; gap: 12px; padding: 16px 20px; border-bottom: 1px solid var(--border); }
.search-wrap { position: relative; flex: 1; max-width: 300px; }
.search-ic { position: absolute; left: 11px; top: 50%; transform: translateY(-50%); width: 14px; height: 14px; color: var(--ink-4); }
.search-input { padding-left: 32px; }

.table-wrap { overflow-x: auto; }
.o-tbl { width: 100%; border-collapse: collapse; }
.o-tbl th {
  text-align: left; font-size: 12px; font-weight: 700; color: var(--ink-4);
  background: var(--cream-2); padding: 10px 20px; border-bottom: 1px solid var(--border);
}
.o-tbl td { padding: 12px 20px; border-bottom: 1px solid var(--border); font-size: 13px; }
.o-tbl tbody tr:last-child td { border-bottom: none; }
.o-id { font-family: ui-monospace, monospace; font-weight: 600; color: var(--ink); }
.o-amount { font-variant-numeric: tabular-nums; }
.o-time { color: var(--ink-4); font-size: 12.5px; font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.o-pay { color: var(--ink-3); }
.ord-badge {
  font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 999px;
  background: rgba(23,160,94,.12); color: var(--sage, #17a05e);
}
.ord-badge.pending { background: rgba(232,164,23,.14); color: #c98c10; }
.ord-badge.cancelled { background: rgba(214,69,56,.12); color: #c2382a; }
.ord-continue {
  font-size: 12px; font-weight: 700; color: var(--terra); background: transparent;
  border: 1px solid var(--terra); border-radius: 999px; padding: 4px 12px;
  cursor: pointer; transition: var(--t); font-family: inherit;
  font-variant-numeric: tabular-nums; min-width: 64px;
}
.ord-continue:hover:not(:disabled) { background: var(--terra); color: white; }
.ord-continue:disabled { opacity: .6; cursor: default; }
.ord-none { color: var(--ink-4); font-size: 12px; }

.o-empty { text-align: center; padding: 60px 0; color: var(--ink-3); font-size: 14px; }
.empty-ic { width: 34px; height: 34px; color: var(--ink-4); margin-bottom: 10px; }

@media (max-width: 800px) {
  .col-time { display: none; }
}
</style>
