<template>
  <div>
    <!-- Welcome Banner -->
    <div class="welcome-banner animate-in">
      <div class="wb-deco wb-deco-1"></div>
      <div class="wb-deco wb-deco-2"></div>
      <div class="wb-left">
        <div class="wb-date">{{ today }}</div>
        <h1 class="wb-title">数据总览</h1>
        <p class="wb-sub">欢迎回来！以下是系统实时运行状态</p>
      </div>
      <div class="wb-right">
        <button class="btn wb-refresh" @click="refresh" :disabled="loading">
          {{ loading ? '加载中…' : '刷新数据' }}
        </button>
      </div>
    </div>

    <!-- Stats Grid -->
    <div class="stats-row" v-if="!loading">
      <div class="stat-card" v-for="(s, i) in statCards" :key="s.label" :style="{animationDelay: i*0.06+'s'}">
        <div class="stat-glow" :style="{background: s.glow}"></div>
        <div class="stat-card-top">
          <div class="stat-icon" :style="{background: s.grad}"><component :is="s.icon" /></div>
          <span class="stat-change" :class="s.trend">{{ s.change }}</span>
        </div>
        <div class="stat-val">{{ s.value }}</div>
        <div class="stat-lbl">{{ s.label }}<span class="stat-hint" v-if="s.hint"> · {{ s.hint }}</span></div>
      </div>
    </div>
    <div class="loading-wrap" v-else>
      <div class="spinner"></div>
    </div>

    <!-- Charts Row -->
    <div class="charts-row" v-if="!loading">
      <!-- Revenue Chart -->
      <div class="card chart-card">
        <div class="chart-header">
          <div>
            <div class="chart-title">充值趋势</div>
            <div class="chart-sub">过去 14 天</div>
          </div>
          <div class="chart-legend">
            <span class="legend-item"><span class="legend-dot" style="background:var(--terra)"></span>充值金额 (¥)</span>
            <span class="legend-item"><span class="legend-dot" style="background:var(--sky)"></span>订单数</span>
          </div>
        </div>
        <div class="bar-chart">
          <div class="bar-col" v-for="(b, i) in revenueChart" :key="i" :title="`${b.day} · ¥${b.amount} / ${b.orders} 单`">
            <div class="bar-bars">
              <div class="bar bar-new" :style="{height: b.amountPct + '%'}"></div>
              <div class="bar bar-act" :style="{height: b.ordersPct + '%'}"></div>
            </div>
            <div class="bar-label">{{ b.day }}</div>
          </div>
        </div>
      </div>

      <!-- Mailbox Distribution -->
      <div class="card chart-card small">
        <div class="chart-header">
          <div class="chart-title">邮箱池状态</div>
        </div>
        <div class="donut-wrap">
          <svg viewBox="0 0 120 120" class="donut-svg">
            <defs>
              <linearGradient id="dgActive" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stop-color="#5f7cf0"/><stop offset="100%" stop-color="#2b50e0"/>
              </linearGradient>
            </defs>
            <circle cx="60" cy="60" r="50" fill="none" stroke="var(--cream-3)" stroke-width="15"/>
            <circle cx="60" cy="60" r="50" fill="none" stroke="url(#dgActive)" stroke-width="15"
              :stroke-dasharray="`${boxUsedRatio * 314} 314`" stroke-dashoffset="78.5" stroke-linecap="round"/>
            <circle cx="60" cy="60" r="50" fill="none" stroke="#ef9a9a" stroke-width="15"
              :stroke-dasharray="`${boxExpiredRatio * 314} 314`" :stroke-dashoffset="`${78.5 - boxUsedRatio * 314}`" stroke-linecap="round"/>
            <circle cx="60" cy="60" r="50" fill="none" stroke="var(--gold)" stroke-width="15"
              :stroke-dasharray="`${boxValidatingRatio * 314} 314`" :stroke-dashoffset="`${78.5 - (boxUsedRatio + boxExpiredRatio) * 314}`" stroke-linecap="round"/>
          </svg>
          <div class="donut-center">
            <div class="donut-val">{{ mailboxStats.total.toLocaleString() }}</div>
            <div class="donut-lbl">邮箱总数</div>
          </div>
        </div>
        <div class="donut-legend">
          <div class="d-legend-item">
            <span class="d-dot" style="background:var(--terra)"></span>
            <span>正常 {{ mailboxStats.active.toLocaleString() }}</span>
          </div>
          <div class="d-legend-item">
            <span class="d-dot" style="background:#ef9a9a"></span>
            <span>已失效 {{ mailboxStats.expired.toLocaleString() }}</span>
          </div>
          <div class="d-legend-item">
            <span class="d-dot" style="background:var(--gold)"></span>
            <span>验证中 {{ mailboxStats.validating.toLocaleString() }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom Row: service ranking + recent orders -->
    <div class="bottom-row" v-if="!loading">
      <!-- Service Ranking -->
      <div class="card rank-card">
        <div class="chart-header">
          <div>
            <div class="chart-title">热门服务</div>
            <div class="chart-sub">按取件权购买数排名</div>
          </div>
          <router-link to="/admin/services" class="btn btn-secondary" style="font-size:13px;padding:6px 14px">
            服务管理 <ArrowForwardOutline class="btn-ic" />
          </router-link>
        </div>
        <div class="rank-list" v-if="serviceRank.length">
          <div class="rank-row" v-for="(s, i) in serviceRank" :key="s.name">
            <span class="rank-no" :class="{top: i < 3}">{{ i + 1 }}</span>
            <span class="rank-logo"><img v-if="s.logo" :src="s.logo" width="16" height="16" alt=""></span>
            <span class="rank-name">{{ s.name }}</span>
            <div class="rank-track"><div class="rank-fill" :style="{width: s.pct + '%'}"></div></div>
            <span class="rank-count">{{ s.count }}</span>
          </div>
        </div>
        <div class="empty-state" v-else style="padding:30px 0;text-align:center;font-size:13px;color:var(--text-muted)">暂无购买数据</div>
      </div>

      <!-- Recent Orders -->
      <div class="data-table recent-table">
        <div class="table-header">
          <div class="table-title">最近充值订单</div>
          <router-link to="/admin/orders" class="btn btn-secondary" style="font-size:13px;padding:6px 14px">
            查看全部 <ArrowForwardOutline class="btn-ic" />
          </router-link>
        </div>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>订单号</th>
                <th>用户</th>
                <th>金额</th>
                <th>状态</th>
                <th>时间</th>
              </tr>
            </thead>
            <tbody v-if="recentOrders.length">
              <tr v-for="o in recentOrders" :key="o.id">
                <td style="font-family:ui-monospace,monospace;font-size:13px;font-weight:600">{{ o.id }}</td>
                <td style="color:var(--text-secondary);font-size:13px">{{ o.user }}</td>
                <td style="font-size:13px;font-variant-numeric:tabular-nums">¥{{ o.amount.toFixed(2) }}</td>
                <td><span class="ord-badge" :class="o.status">{{ orderStatusText(o.status) }}</span></td>
                <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ o.created_at }}</td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr><td colspan="5" style="text-align:center;color:var(--text-muted);font-size:13px;padding:26px 0">暂无订单</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import {
  PeopleOutline, MailOutline, AppsOutline, CashOutline,
  WalletOutline, KeyOutline, ArrowForwardOutline,
} from '@vicons/ionicons5'
import { dashboardApi } from '@/api/dashboard'
import message from '@/utils/message'

const loading = ref(true)

const today = new Date().toLocaleDateString('zh-CN', { timeZone: 'Asia/Shanghai', month: 'long', day: 'numeric', weekday: 'long' })

const dash = ref({
  users: { total: 0, active: 0, today: 0 },
  mailboxes: { total: 0, active: 0, expired: 0, validating: 0 },
  services: { total: 0, active: 0 },
  purchases: { active: 0, expired: 0, today: 0 },
  orders: { today_amount: 0, today_orders: 0, yesterday_amount: 0, total_amount: 0 },
  trend: [],
  top_services: [],
  recent_orders: [],
})

const mailboxStats = computed(() => dash.value.mailboxes)

/* 今日充值环比昨日 */
const todayChange = computed(() => {
  const { today_amount: t, yesterday_amount: y } = dash.value.orders
  if (!y) return { text: t ? '+100%' : '—', trend: t ? 'up' : 'flat' }
  const pct = (t - y) / y * 100
  return { text: `${pct >= 0 ? '+' : ''}${pct.toFixed(1)}%`, trend: pct > 0 ? 'up' : pct < 0 ? 'down' : 'flat' }
})

const statCards = computed(() => [
  {
    label: '总用户数', value: dash.value.users.total.toLocaleString(),
    hint: `活跃 ${dash.value.users.active.toLocaleString()}`,
    icon: PeopleOutline, grad: 'linear-gradient(135deg,#5f7cf0,#2b50e0)',
    glow: 'radial-gradient(circle, rgba(43,80,224,.09), transparent 70%)',
    change: `+${dash.value.users.today} 今日`, trend: dash.value.users.today > 0 ? 'up' : 'flat'
  },
  {
    label: '邮箱池', value: dash.value.mailboxes.total.toLocaleString(),
    hint: `正常 ${dash.value.mailboxes.active}`,
    icon: MailOutline, grad: 'linear-gradient(135deg,#5ec8f2,#0e93d3)',
    glow: 'radial-gradient(circle, rgba(14,147,211,.09), transparent 70%)',
    change: `验证中 ${dash.value.mailboxes.validating}`, trend: 'flat'
  },
  {
    label: '上架服务', value: dash.value.services.active.toLocaleString(),
    hint: `共 ${dash.value.services.total} 个`,
    icon: AppsOutline, grad: 'linear-gradient(135deg,#3ecf8e,#17a05e)',
    glow: 'radial-gradient(circle, rgba(23,160,94,.09), transparent 70%)',
    change: '稳定', trend: 'flat'
  },
  {
    label: '今日充值', value: `¥${dash.value.orders.today_amount.toFixed(2)}`,
    hint: `昨日 ¥${dash.value.orders.yesterday_amount.toFixed(2)}`,
    icon: CashOutline, grad: 'linear-gradient(135deg,#f7c04a,#e8a417)',
    glow: 'radial-gradient(circle, rgba(232,164,23,.1), transparent 70%)',
    change: todayChange.value.text, trend: todayChange.value.trend
  },
  {
    label: '累计充值金额', value: `¥${dash.value.orders.total_amount.toFixed(2)}`,
    icon: WalletOutline, grad: 'linear-gradient(135deg,#b58af9,#8b5cf6)',
    glow: 'radial-gradient(circle, rgba(139,92,246,.09), transparent 70%)',
    change: '累计', trend: 'flat'
  },
  {
    label: '取件权（使用中）', value: dash.value.purchases.active.toLocaleString(),
    hint: `已过期 ${dash.value.purchases.expired}`,
    icon: KeyOutline, grad: 'linear-gradient(135deg,#f48080,#d64545)',
    glow: 'radial-gradient(circle, rgba(214,69,69,.08), transparent 70%)',
    change: `+${dash.value.purchases.today} 今日`, trend: dash.value.purchases.today > 0 ? 'up' : 'flat'
  },
])

/* 邮箱池占比 */
const boxUsedRatio = computed(() => {
  const m = dash.value.mailboxes
  return m.total ? m.active / m.total : 0
})
const boxExpiredRatio = computed(() => {
  const m = dash.value.mailboxes
  return m.total ? m.expired / m.total : 0
})
const boxValidatingRatio = computed(() => {
  const m = dash.value.mailboxes
  return m.total ? m.validating / m.total : 0
})

/* 过去 14 天充值趋势 */
const revenueChart = computed(() => {
  const raw = dash.value.trend
  const maxA = Math.max(1, ...raw.map(d => d.amount))
  const maxO = Math.max(1, ...raw.map(d => d.orders))
  return raw.map(d => ({
    ...d,
    amountPct: Math.round(d.amount / maxA * 100),
    ordersPct: Math.round(d.orders / maxO * 100),
  }))
})

/* 热门服务排名（按取件权购买数） */
const serviceRank = computed(() => {
  const raw = dash.value.top_services
  const max = Math.max(1, ...raw.map(s => s.count))
  return raw.map(s => ({ ...s, pct: Math.round(s.count / max * 100) }))
})

/* 最近充值订单 */
const recentOrders = computed(() => dash.value.recent_orders)
function orderStatusText(v) { return v === 'paid' ? '已支付' : v === 'pending' ? '待支付' : '已取消' }

async function refresh() {
  loading.value = true
  try {
    const res = await dashboardApi.get()
    dash.value = res.data
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => refresh())
</script>

<style scoped>
/* ── Welcome Banner ── */
.welcome-banner {
  position: relative; overflow: hidden;
  display: flex; justify-content: space-between; align-items: center; gap: 20px; flex-wrap: wrap;
  padding: 30px 34px; margin-bottom: 26px;
  background: linear-gradient(120deg, #edf1fd 0%, #f5f8ff 55%, #fcfbff 100%);
  border: 1px solid rgba(43,80,224,.12); border-radius: var(--r-xl);
}
.wb-deco { position: absolute; border-radius: 50%; pointer-events: none; }
.wb-deco-1 {
  width: 260px; height: 260px; right: -60px; top: -110px;
  background: radial-gradient(circle, rgba(43,80,224,.1), transparent 70%);
}
.wb-deco-2 {
  width: 180px; height: 180px; right: 220px; bottom: -110px;
  background: radial-gradient(circle, rgba(14,147,211,.08), transparent 70%);
}
.wb-left { position: relative; z-index: 1; }
.wb-date {
  font-size: 11.5px; font-weight: 700; letter-spacing: 1.6px; text-transform: uppercase;
  color: var(--terra); margin-bottom: 8px;
}
.wb-title {
  font-family: 'DM Serif Display', serif; font-weight: 400;
  font-size: 32px; letter-spacing: -.5px; margin-bottom: 6px;
}
.wb-sub { font-size: 14px; color: var(--ink-3); }
.wb-right { position: relative; z-index: 1; display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.wb-refresh {
  background: var(--terra); color: white; box-shadow: var(--sh-terra);
}
.wb-refresh:hover { background: var(--terra-2); transform: translateY(-1px); }
.wb-refresh:disabled { opacity: .6; cursor: not-allowed; transform: none; }

/* ── Stat Cards ── */
.stats-row {
  display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 20px; margin-bottom: 24px;
}
.stat-card {
  position: relative; overflow: hidden;
  background: white; border: 1px solid var(--border); border-radius: 20px;
  padding: 24px; box-shadow: var(--sh1); transition: var(--t);
  animation: fadeInUp .5s var(--ease) both;
}
.stat-card:hover { transform: translateY(-4px); box-shadow: var(--sh2); border-color: var(--border-2); }
.stat-glow { position: absolute; width: 150px; height: 150px; top: -50px; right: -50px; border-radius: 50%; pointer-events: none; }
.stat-card-top { position: relative; display: flex; justify-content: space-between; align-items: center; margin-bottom: 18px; }
.stat-icon {
  width: 46px; height: 46px; border-radius: 14px; color: white;
  display: flex; align-items: center; justify-content: center;
  box-shadow: 0 6px 14px rgba(16,24,40,.14);
}
.stat-icon svg { width: 22px; height: 22px; }
.stat-change { font-size: 11.5px; font-weight: 700; padding: 4px 10px; border-radius: 999px; }
.stat-change.up { background: var(--sage-soft); color: var(--sage); }
.stat-change.down { background: rgba(214,69,69,.1); color: var(--red); }
.stat-change.flat { background: var(--cream-2); color: var(--ink-4); }
.stat-val {
  position: relative; font-family: 'DM Serif Display', serif; font-weight: 400;
  font-size: 38px; line-height: 1; margin-bottom: 8px; font-variant-numeric: tabular-nums;
}
.stat-lbl { position: relative; font-size: 13px; color: var(--ink-3); }
.stat-hint { color: var(--ink-4); }

/* ── Charts ── */
.charts-row { display: grid; grid-template-columns: minmax(0,1fr) 340px; gap: 20px; margin-bottom: 24px; }
.chart-card { padding: 26px; border-radius: 20px; }
.chart-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 24px; }
.chart-title { font-size: 15px; font-weight: 700; margin-bottom: 3px; }
.chart-sub { font-size: 12px; color: var(--text-muted); }
.chart-legend { display: flex; gap: 16px; }
.legend-item { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-secondary); }
.legend-dot { width: 8px; height: 8px; border-radius: 50%; }

.bar-chart {
  display: flex; gap: 8px; height: 190px; padding-top: 6px;
  background: repeating-linear-gradient(to top, transparent 0 45px, var(--cream-2) 45px 46px);
  border-bottom: 1px solid var(--cream-3);
}
.bar-col { flex: 1; min-width: 0; display: flex; flex-direction: column; height: 100%; }
.bar-bars { flex: 1; display: flex; align-items: flex-end; justify-content: center; gap: 4px; }
.bar { width: 10px; min-height: 4px; border-radius: 5px 5px 2px 2px; transition: filter .25s var(--ease), height .5s var(--ease); }
.bar-new { background: linear-gradient(to top, #2b50e0, #5f7cf0); }
.bar-act { background: linear-gradient(to top, #0e93d3, #5ec8f2); opacity: .85; }
.bar-col:hover .bar { filter: brightness(1.15); }
.bar-label { text-align: center; font-size: 10px; color: var(--ink-4); padding: 8px 0 2px; }

/* Donut */
.donut-wrap { position: relative; width: 170px; height: 170px; margin: 6px auto 22px; }
.donut-svg { width: 100%; height: 100%; transform: rotate(-90deg); }
.donut-center { position: absolute; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; }
.donut-val { font-family: 'DM Serif Display', serif; font-size: 30px; line-height: 1; font-variant-numeric: tabular-nums; }
.donut-lbl { font-size: 12px; color: var(--text-muted); margin-top: 5px; }
.donut-legend { display: flex; flex-direction: column; gap: 10px; }
.d-legend-item { display: flex; align-items: center; gap: 10px; font-size: 13px; color: var(--text-secondary); }
.d-dot { width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0; }

/* ── Bottom Row ── */
.bottom-row { display: grid; grid-template-columns: 380px minmax(0,1fr); gap: 20px; }
.rank-card { padding: 26px; border-radius: 20px; }
.rank-list { display: flex; flex-direction: column; gap: 16px; }
.rank-row { display: flex; align-items: center; gap: 10px; }
.rank-no {
  width: 22px; height: 22px; border-radius: 7px; flex-shrink: 0;
  display: inline-flex; align-items: center; justify-content: center;
  font-size: 11.5px; font-weight: 700;
  background: var(--cream-2); color: var(--ink-4);
}
.rank-no.top { background: var(--terra-soft); color: var(--terra); }
.rank-logo {
  width: 28px; height: 28px; border-radius: 8px; flex-shrink: 0;
  background: white; border: 1px solid var(--border);
  display: inline-flex; align-items: center; justify-content: center;
}
.rank-name { font-size: 13.5px; font-weight: 600; width: 76px; flex-shrink: 0; }
.rank-track { flex: 1; height: 8px; border-radius: 999px; background: var(--cream-2); overflow: hidden; }
.rank-fill {
  height: 100%; border-radius: 999px;
  background: linear-gradient(to right, #5f7cf0, #2b50e0);
  transition: width .5s var(--ease);
}
.rank-count {
  width: 34px; text-align: right; flex-shrink: 0;
  font-size: 13px; font-weight: 700; font-variant-numeric: tabular-nums;
  color: var(--text-secondary);
}

/* Recent table */
.recent-table { border-radius: 20px; }
.ord-badge {
  font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 999px;
  background: var(--sage-soft); color: var(--sage);
}
.ord-badge.pending { background: rgba(232,164,23,.14); color: #c98c10; }
.ord-badge.cancelled { background: rgba(214,69,56,.12); color: #c2382a; }

@media (max-width: 1100px) {
  .charts-row { grid-template-columns: 1fr; }
  .bottom-row { grid-template-columns: 1fr; }
}
@media (max-width: 640px) {
  .welcome-banner { padding: 24px; }
  .wb-title { font-size: 26px; }
}
</style>
