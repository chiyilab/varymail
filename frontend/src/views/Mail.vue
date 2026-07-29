<template>
  <section class="page">
    <div class="page-inner">
      <div class="mail-layout">
        <!-- ══ 左侧：购买面板 ══ -->
        <aside class="buy-panel card-w">
          <div class="bp-head">
            <div class="bp-head-icon">
              <MailOutline style="width:18px;height:18px" />
            </div>
            <div>
              <div class="bp-title">购买邮箱取件</div>
              <div class="bp-sub">统一价 ￥{{ PRICE.toFixed(2) }} / 个 · 即买即用</div>
            </div>
          </div>

          <div class="bp-step">
            <div class="bp-step-h">选择服务，点击购买</div>
            <div class="search-wrap">
              <SearchOutline class="search-ic" />
              <input class="s-input" v-model="svcKeyword" placeholder="搜索服务…" />
            </div>
            <div class="bp-svc-list">
              <div class="bp-loading" v-if="svcLoading">
                <span class="bp-spinner"></span>
              </div>
              <template v-else>
                <div
                  class="bp-svc"
                  v-for="s in filteredServices"
                  :key="s.id"
                  :class="{ disabled: s.stock === 'out' }"
                >
                  <span class="b-icon"><img :src="s.logo" width="18" height="18" alt=""></span>
                  <span class="bp-svc-name">{{ s.name }}</span>
                  <span class="b-stock" :class="{ low: s.stock === 'low', out: s.stock === 'out' }">{{ stockText(s.stock) }}</span>
                  <button class="bp-buy-btn" :disabled="s.stock === 'out' || buying === s.id" title="购买" @click="buy(s)">
                    <CartOutline style="width:14px;height:14px" />
                  </button>
                </div>
                <div class="bp-empty" v-if="!filteredServices.length">没有可购买的服务</div>
              </template>
            </div>
            <ul class="tips-ul">
              <li>只能收到所购服务的邮件，其他服务不可见</li>
              <li>同一邮箱同一服务只出售一次，你独享该服务</li>
              <li>真实长期邮箱，随时回来收二验、重置密码</li>
            </ul>
          </div>
        </aside>

        <!-- ══ 右侧：我的邮箱 ══ -->
        <div class="box-panel">
          <div class="page-head-row">
            <div>
              <h1 class="page-title">我的邮箱</h1>
              <p class="page-desc">左侧下单后邮箱会立即出现在这里，点「收件箱」实时查看该服务的来信。</p>
            </div>
          </div>

          <div class="mb-toolbar card-w">
            <div class="search-wrap">
              <SearchOutline class="search-ic" />
              <input class="s-input" v-model="keyword" placeholder="搜索邮箱地址或服务…" />
            </div>
            <UiSelect style="width:130px" v-model="statusFilter" :options="[
              { label: '全部状态', value: '' },
              { label: '有效', value: 'active' },
              { label: '已过期', value: 'expired' },
            ]" />
          </div>

          <div class="mb-table card-w">
            <div class="m-thead">
              <span>邮箱地址</span>
              <span>服务</span>
              <span class="col-time">购买时间</span>
              <span>状态</span>
              <span class="col-act-h">操作</span>
            </div>

            <div class="m-row" v-for="m in boxes" :key="m.id">
              <span class="m-email">
                <span class="m-email-text">{{ m.email }}</span>
                <button class="copy-btn" :title="copied === m.email ? '已复制' : '复制'" @click="copy(m.email)">
                  <CheckmarkOutline v-if="copied === m.email" class="copy-ic ok" />
                  <CopyOutline v-else class="copy-ic" />
                </button>
              </span>
              <span class="m-svc">
                <span class="m-icon"><img :src="m.logo" width="16" height="16" alt=""></span>
                {{ m.service }}
              </span>
              <span class="col-time m-time">{{ m.created_at }}</span>
              <span class="m-status" :class="m.status">{{ m.status === 'active' ? '有效' : '已过期' }}</span>
              <span class="m-actions">
                <button class="btn btn-primary m-btn" :disabled="m.status !== 'active'" @click="openInbox(m)">收件箱</button>
              </span>
            </div>

            <div class="m-empty" v-if="!boxes.length">
              <MailOpenOutline class="empty-ic" />
              <p>还没有邮箱，在左侧选择服务购买一个吧</p>
            </div>

            <div class="pagination" v-if="total">
              <UiPagination v-model:page="page" :total="total" :page-size="pageSize" />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 取件弹窗 -->
    <div class="mail-mask" v-if="inboxBox" @click.self="closeInbox">
      <div class="mail-modal">
        <div class="mail-head">
          <div>
            <div class="mail-title">
              <span class="m-icon"><img :src="inboxBox.logo" width="16" height="16" alt=""></span>
              {{ inboxBox.email }}
            </div>
            <div class="mail-sub">{{ inboxBox.service }} 收件箱</div>
          </div>
          <button class="btn btn-outline mail-close" @click="closeInbox">关闭</button>
        </div>
        <div class="mail-body">
          <div class="mail-list" @scroll="onListScroll">
            <div
              class="mail-item"
              v-for="(m, i) in inboxMsgs"
              :key="m.id"
              :class="{active: i === msgSelected}"
              @click="selectMsg(i)"
            >
              <div class="mi-from">{{ m.from_name || m.from }}</div>
              <div class="mi-subject">{{ m.subject || '(无主题)' }}</div>
              <div class="mi-time">{{ fmtTime(m.received_at) }}</div>
            </div>
            <div class="mail-empty" v-if="!inboxMsgs.length && !msgLoading">暂无邮件，等待新邮件…</div>
            <div class="mail-foot" v-if="msgLoading">加载中…</div>
            <div class="mail-foot" v-else-if="inboxMsgs.length && !msgHasMore">没有更多了</div>
          </div>
          <div class="mail-detail">
            <template v-if="detail">
              <div class="md-meta">
                <div class="md-subject">{{ detail.subject || '(无主题)' }}</div>
                <div class="md-from">{{ detail.from_name }} &lt;{{ detail.from }}&gt;</div>
                <div class="md-time">{{ fmtTime(detail.received_at) }}</div>
              </div>
              <div class="md-body" v-if="detail.html" v-html="sanitizeMailHtml(detail.html)"></div>
              <div class="md-body md-text" v-else>{{ detail.text }}</div>
            </template>
            <div class="mail-empty" v-else-if="detailLoading">加载邮件…</div>
            <div class="mail-empty" v-else>选择左侧邮件查看内容</div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { SearchOutline, CopyOutline, CheckmarkOutline, MailOpenOutline, MailOutline, CartOutline } from '@vicons/ionicons5'
import UiSelect from '@/components/UiSelect.vue'
import UiPagination from '@/components/UiPagination.vue'
import { purchaseApi } from '@/api/purchase'
import { useAuthStore } from '@/stores/auth'
import message from '@/utils/message'
import { openSSE } from '@/utils/sse'
import { sanitizeMailHtml } from '@/utils/sanitize'

const auth = useAuthStore()

/* ── 左侧：购买 ── */
const PRICE = ref(0.02)
const svcKeyword = ref('')
const services = ref([])
const buying = ref(0) // 正在购买的服务 id
const svcLoading = ref(true)

async function loadServices() {
  svcLoading.value = true
  try {
    const res = await purchaseApi.shopServices()
    services.value = res.data.items || []
    if (typeof res.data.price === 'number') PRICE.value = res.data.price
  } catch (e) {
    message.error(e.response?.data?.message || '加载服务失败')
  } finally {
    svcLoading.value = false
  }
}

const filteredServices = computed(() => {
  const k = svcKeyword.value.trim().toLowerCase()
  const list = k ? services.value.filter(s => s.name.toLowerCase().includes(k)) : services.value.slice()
  return list.sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base', numeric: true }))
})

function stockText(s) {
  return s === 'out' ? '缺货' : s === 'low' ? '少量' : '充足'
}

async function buy(s) {
  if (s.stock === 'out' || buying.value) return
  buying.value = s.id
  try {
    const res = await purchaseApi.buy(s.id)
    const item = res.data.item
    // 新行插最前，超一页去掉最后一条（同后台导入做法）
    if (page.value === 1 && !keyword.value.trim() && !statusFilter.value) {
      boxes.value = [item, ...boxes.value.filter(b => b.id !== item.id)].slice(0, pageSize)
      total.value += 1
    } else if (keyword.value.trim() || statusFilter.value) {
      keyword.value = ''
      statusFilter.value = ''
    } else {
      page.value = 1
    }
    if (typeof res.data.balance === 'number' && auth.user) auth.user.recharged = res.data.balance
    message.success('购买成功：' + item.email)
    loadServices() // 刷新库存档位
  } catch (e) {
    message.error(e.response?.data?.message || '购买失败')
  } finally {
    buying.value = 0
  }
}

/* ── 右侧：我的邮箱（服务端分页 10 条，状态联动邮箱） ── */
const keyword = ref('')
const statusFilter = ref('')
const copied = ref('')
const boxes = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10

async function reload() {
  try {
    const res = await purchaseApi.mine({
      page: page.value, pageSize,
      keyword: keyword.value.trim(), status: statusFilter.value,
    })
    boxes.value = res.data.items || []
    total.value = res.data.total || 0
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  }
}
watch(page, reload)
watch([keyword, statusFilter], () => { page.value === 1 ? reload() : (page.value = 1) })
onMounted(() => { loadServices(); reload() })

async function copy(text) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = text
    setTimeout(() => { if (copied.value === text) copied.value = '' }, 1500)
  } catch (e) { /* clipboard unavailable */ }
}

/* ── 取件弹窗：真实取件，滚动分页 + SSE 实时新邮件（发件人后端锁定） ── */
const inboxBox = ref(null)
const inboxMsgs = ref([])
const msgSelected = ref(-1)
const detail = ref(null)
const detailLoading = ref(false)
const msgPage = ref(0)
const msgHasMore = ref(false)
const msgLoading = ref(false)
let es = null

function openInbox(m) {
  if (m.status !== 'active') return
  inboxBox.value = m
  document.body.style.overflow = 'hidden'
  inboxMsgs.value = []
  detail.value = null
  msgSelected.value = -1
  msgPage.value = 0
  msgHasMore.value = true
  loadMore(true)
  openStream()
}
function closeInbox() {
  closeStream()
  inboxBox.value = null
  inboxMsgs.value = []
  detail.value = null
  document.body.style.overflow = ''
}

// SSE 实时监听新邮件：弹窗打开时开，关闭时断开
function openStream() {
  closeStream()
  if (!inboxBox.value) return
  es = openSSE(purchaseApi.streamUrl(inboxBox.value.id), {
    mail(data) {
      try {
        const m = JSON.parse(data)
        if (!m.id || inboxMsgs.value.some(x => x.id === m.id)) return
        inboxMsgs.value.unshift(m)
        if (msgSelected.value >= 0) msgSelected.value++
      } catch { /* 忽略非法数据 */ }
    },
  })
}
function closeStream() {
  if (es) { es.close(); es = null }
}
async function loadMore(selectFirst = false) {
  if (msgLoading.value || !msgHasMore.value || !inboxBox.value) return
  msgLoading.value = true
  const next = msgPage.value + 1
  try {
    const res = await purchaseApi.messages(inboxBox.value.id, { page: next, pageSize: 20 })
    inboxMsgs.value.push(...(res.data.items || []))
    msgHasMore.value = !!res.data.has_more
    msgPage.value = next
    if (selectFirst && inboxMsgs.value.length) selectMsg(0)
  } catch (e) {
    message.error(e.response?.data?.message || '取件失败，邮箱可能已失效')
    msgHasMore.value = false
  } finally {
    msgLoading.value = false
  }
}
function onListScroll(e) {
  const el = e.target
  if (el.scrollHeight - el.scrollTop - el.clientHeight < 80) loadMore()
}
async function selectMsg(i) {
  msgSelected.value = i
  const m = inboxMsgs.value[i]
  if (!m) return
  detail.value = null
  detailLoading.value = true
  try {
    const res = await purchaseApi.message(inboxBox.value.id, m.id)
    detail.value = res.data
  } catch (e) {
    message.error(e.response?.data?.message || '读取邮件失败')
  } finally {
    detailLoading.value = false
  }
}

function fmtTime(t) {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN', {
    timeZone: 'Asia/Shanghai', hourCycle: 'h23',
    year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit',
  }).replace(/\//g, '-')
}

onBeforeUnmount(closeInbox)
</script>

<style scoped>
.page { padding-top: calc(var(--nav-h) + 36px); padding-bottom: 96px; }
.page-inner { max-width: 1304px; margin: 0 auto; padding: 0 32px; }

.card-w { background: white; border: 1px solid var(--border); border-radius: var(--r-l); box-shadow: var(--sh1); }

.mail-layout { display: grid; grid-template-columns: 320px 1fr; gap: 20px; align-items: start; }

/* ── 左侧购买面板 ── */
.buy-panel { position: sticky; top: calc(var(--nav-h) + 20px); overflow: hidden; }
.bp-head {
  display: flex; align-items: center; gap: 12px; padding: 18px 20px;
  background: linear-gradient(135deg, var(--terra) 0%, var(--terra-light) 100%);
  color: white;
}
.bp-head-icon {
  width: 38px; height: 38px; border-radius: 10px; background: rgba(255,255,255,.16);
  display: flex; align-items: center; justify-content: center; flex-shrink: 0;
}
.bp-title { font-size: 15px; font-weight: 800; }
.bp-sub { font-size: 12px; opacity: .85; margin-top: 2px; }

.bp-step { padding: 16px 16px 18px; }
.bp-step + .bp-step { border-top: 1px solid var(--border); }
.bp-step-h { font-size: 12.5px; font-weight: 800; color: var(--ink); margin-bottom: 10px; }

.bp-svc-list { margin-top: 10px; height: 460px; overflow-y: auto; display: flex; flex-direction: column; gap: 6px; align-content: flex-start; }
.bp-svc { flex-shrink: 0; }
.bp-svc {
  display: flex; align-items: center; gap: 10px;
  padding: 9px 10px; border: 1px solid var(--border); border-radius: var(--r-s);
  transition: var(--t); background: white;
}
.bp-buy-btn {
  width: 30px; height: 30px; border-radius: 8px; border: none; flex-shrink: 0;
  background: var(--terra); color: white; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  transition: var(--t); box-shadow: var(--sh-terra);
}
.bp-buy-btn:hover { background: var(--terra-2); transform: translateY(-1px); }
.bp-buy-btn:disabled { opacity: .4; cursor: not-allowed; transform: none; box-shadow: none; }
.bp-svc:hover { border-color: var(--terra); }
.bp-svc.disabled { opacity: .5; }
.bp-svc-name { flex: 1; font-size: 13px; font-weight: 700; color: var(--ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.bp-empty { padding: 24px 0; text-align: center; font-size: 12.5px; color: var(--ink-4); }
.bp-loading { flex: 1; display: flex; align-items: center; justify-content: center; padding: 40px 0; }
.bp-spinner { width: 26px; height: 26px; border-radius: 50%; border: 3px solid var(--cream-2); border-top-color: var(--terra); animation: bp-spin .7s linear infinite; }
@keyframes bp-spin { to { transform: rotate(360deg); } }

.b-icon { width: 30px; height: 30px; border-radius: 8px; background: var(--cream-2); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
.b-icon.sm { width: 24px; height: 24px; border-radius: 7px; }
.b-stock { font-size: 10.5px; font-weight: 700; padding: 3px 8px; border-radius: 999px; background: var(--sage-soft); color: var(--sage); flex-shrink: 0; }
.b-stock.low { background: rgba(232,164,23,.14); color: #c98c10; }
.b-stock.out { background: rgba(214,69,56,.12); color: #c2382a; }


.tips-ul { list-style: none; display: flex; flex-direction: column; gap: 7px; margin-top: 14px; }
.tips-ul li { font-size: 12px; color: var(--ink-3); line-height: 1.6; padding-left: 14px; position: relative; }
.tips-ul li::before { content: ''; position: absolute; left: 0; top: 7px; width: 5px; height: 5px; border-radius: 50%; background: var(--terra); opacity: .55; }

/* ── 右侧我的邮箱 ── */
.page-head-row { margin-bottom: 20px; }
.page-title { font-size: clamp(22px, 2.6vw, 28px); font-weight: 800; color: var(--ink); margin-bottom: 6px; }
.page-desc { font-size: 13.5px; color: var(--ink-3); }

.mb-toolbar { display: flex; gap: 12px; padding: 14px 16px; margin-bottom: 16px; flex-wrap: wrap; }
.search-wrap { position: relative; display: flex; align-items: center; flex: 1; max-width: 360px; }
.search-ic { position: absolute; left: 12px; top: 50%; transform: translateY(-50%); width: 15px; height: 15px; color: var(--ink-4); pointer-events: none; }
.s-input {
  width: 100%; padding: 9px 12px 9px 34px;
  border: 1px solid var(--border-2); border-radius: var(--r-s);
  font-size: 13px; color: var(--ink); outline: none; font-family: inherit;
  transition: var(--t); background: white;
}
.s-input:focus { border-color: var(--terra); box-shadow: 0 0 0 3px var(--terra-soft); }

.mb-table { overflow: hidden; }
.m-thead, .m-row {
  display: grid; grid-template-columns: 1.5fr 1fr .9fr 72px 90px;
  gap: 14px; align-items: center; padding: 13px 20px;
}
.col-act-h { text-align: right; }
.m-thead {
  background: var(--cream-2); border-bottom: 1px solid var(--border);
  font-size: 12px; font-weight: 700; color: var(--ink-3);
}
.m-row { border-bottom: 1px solid var(--border); transition: var(--t); }
.m-row:last-of-type { border-bottom: none; }
.m-row:hover { background: var(--cream); }

.m-email { display: flex; align-items: center; gap: 8px; min-width: 0; }
.m-email-text { font-size: 13.5px; font-weight: 600; color: var(--ink); font-family: ui-monospace, monospace; overflow: hidden; text-overflow: ellipsis; }
.copy-btn { background: none; border: none; cursor: pointer; padding: 4px; display: inline-flex; border-radius: 6px; transition: var(--t); }
.copy-btn:hover { background: var(--cream-2); }
.copy-ic { width: 14px; height: 14px; color: var(--ink-4); }
.copy-ic.ok { color: var(--sage); }

.m-svc { display: flex; align-items: center; gap: 8px; font-size: 13px; font-weight: 600; color: var(--ink-2); }
.m-icon { width: 26px; height: 26px; border-radius: 7px; background: var(--cream-2); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
.m-time { font-size: 12.5px; color: var(--ink-4); font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.m-status { font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 999px; justify-self: start; }
.m-status.active { background: var(--sage-soft); color: var(--sage); }
.m-status.expired { background: var(--cream-3); color: var(--ink-4); }
.m-actions { display: flex; justify-content: flex-end; }
.m-btn { font-size: 12.5px; padding: 8px 16px; }
.m-btn:disabled { opacity: .4; cursor: not-allowed; transform: none; box-shadow: none; }

.m-empty { padding: 60px 20px; text-align: center; color: var(--ink-4); font-size: 14px; }
.empty-ic { width: 36px; height: 36px; margin-bottom: 10px; color: var(--ink-4); }

.w-full { width: 100%; }

/* 取件弹窗 */
.mail-mask {
  position: fixed; inset: 0; z-index: 200;
  background: rgba(16,24,40,.4); backdrop-filter: blur(4px);
  display: flex; align-items: center; justify-content: center; padding: 24px;
}
.mail-modal {
  width: min(980px, 100%); height: min(640px, 90vh);
  background: white; border-radius: var(--r-xl);
  box-shadow: 0 24px 64px rgba(16,24,40,.25);
  display: flex; flex-direction: column; overflow: hidden;
  animation: pop .18s var(--ease);
}
@keyframes pop { from { opacity: 0; transform: scale(.97) translateY(8px); } }
.mail-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 18px 24px; border-bottom: 1px solid var(--border); flex-shrink: 0;
}
.mail-title { display: flex; align-items: center; gap: 10px; font-size: 15.5px; font-weight: 700; color: var(--ink); font-family: ui-monospace, monospace; }
.mail-sub { font-size: 12.5px; color: var(--ink-4); margin-top: 4px; }
.mail-close { font-size: 13px; padding: 8px 18px; }

.mail-body { flex: 1; display: grid; grid-template-columns: 280px 1fr; min-height: 0; }
.mail-list { border-right: 1px solid var(--border); overflow-y: auto; background: var(--cream); }
.mail-item { padding: 14px 18px; border-bottom: 1px solid var(--border); cursor: pointer; transition: var(--t); }
.mail-item:hover { background: var(--cream-2); }
.mail-item.active { background: white; border-left: 3px solid var(--terra); padding-left: 15px; }
.mi-from { font-size: 12px; font-weight: 700; color: var(--terra); margin-bottom: 3px; }
.mi-subject { font-size: 13px; font-weight: 600; color: var(--ink); line-height: 1.4; margin-bottom: 4px; }
.mi-time { font-size: 11.5px; color: var(--ink-4); font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }

.mail-detail { overflow-y: auto; display: flex; flex-direction: column; }
.md-meta { padding: 20px 26px; border-bottom: 1px solid var(--border); }
.md-subject { font-size: 17px; font-weight: 800; color: var(--ink); margin-bottom: 8px; }
.md-from { font-size: 13px; color: var(--ink-3); margin-bottom: 3px; }
.md-time { font-size: 12px; color: var(--ink-4); font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.md-body { padding: 24px 26px; font-size: 14px; color: var(--ink-2); line-height: 1.9; }
.md-body p { margin-bottom: 10px; }
.md-code {
  display: inline-block; margin-top: 10px;
  font-size: 26px; font-weight: 800; letter-spacing: 6px;
  color: var(--terra); background: var(--terra-soft);
  border: 1px dashed rgba(43,80,224,.35); border-radius: var(--r);
  padding: 12px 26px; font-family: ui-monospace, monospace;
}
.mail-empty { padding: 40px 20px; text-align: center; font-size: 13px; color: var(--ink-4); }

@media (max-width: 900px) {
  .mail-layout { grid-template-columns: 1fr; }
  .buy-panel { position: static; }
  .col-time { display: none; }
  .m-thead, .m-row { grid-template-columns: 1.4fr 1fr 72px 90px; }
  .mail-body { grid-template-columns: 1fr; }
  .mail-detail { display: none; }
}

.mail-foot { padding: 12px 18px; text-align: center; font-size: 12px; color: var(--ink-4); }
.md-text { white-space: pre-wrap; }
</style>
