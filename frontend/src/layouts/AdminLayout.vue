<template>
  <div class="admin-layout">
    <!-- Sidebar -->
    <aside class="admin-sidebar">
      <router-link to="/" class="sidebar-logo">
        <span class="logo-mark logo-sm">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none">
            <path d="M3.5 8.5v7.2a3.3 3.3 0 0 0 3.3 3.3h10.4a3.3 3.3 0 0 0 3.3-3.3V8.5" stroke="white" stroke-width="1.9" stroke-linecap="round"/>
            <path d="M3.5 8.5 12 3.6l8.5 4.9-8.5 5.2-8.5-5.2Z" stroke="white" stroke-width="1.9" stroke-linejoin="round"/>
            <path d="M9.2 15.7v3.3M14.8 15.7v3.3" stroke="white" stroke-width="1.9" stroke-linecap="round" opacity=".85"/>
          </svg>
        </span>
        <span class="sidebar-logo-text">Var<em class="logo-em">Y</em>Mail</span>
      </router-link>

      <nav class="sidebar-nav">
        <div class="sidebar-section-label">主菜单</div>
        <router-link to="/dashboard" class="sidebar-item" active-class="active">
          <span class="si-icon"><BarChartOutline /></span>
          数据总览
        </router-link>
        <router-link to="/users" class="sidebar-item" active-class="active">
          <span class="si-icon"><PeopleOutline /></span>
          用户管理
        </router-link>
        <router-link to="/admin/services" class="sidebar-item" active-class="active">
          <span class="si-icon"><AppsOutline /></span>
          服务管理
        </router-link>
        <router-link to="/admin/mailboxes" class="sidebar-item" active-class="active">
          <span class="si-icon"><MailOutline /></span>
          邮箱管理
        </router-link>
        <router-link to="/admin/orders" class="sidebar-item" active-class="active">
          <span class="si-icon"><ReceiptOutline /></span>
          订单管理
        </router-link>
        <router-link to="/admin/purchases" class="sidebar-item" active-class="active">
          <span class="si-icon"><CartOutline /></span>
          购买管理
        </router-link>

        <div class="sidebar-section-label" style="margin-top:8px">系统</div>
        <router-link to="/admin/settings" class="sidebar-item" active-class="active">
          <span class="si-icon"><SettingsOutline /></span>
          系统设置
        </router-link>
      </nav>

      <div class="sidebar-footer">
        <button type="button" class="qq-ad" title="点击复制 QQ 群号" @click="copyQqGroup">
          <span class="qq-ad-badge">QQ</span>
          <span class="qq-ad-body">
            <span class="qq-ad-title">{{ qqCopied ? '已复制群号 ✓' : '官方交流群' }}</span>
            <span class="qq-ad-num">1106849765</span>
          </span>
        </button>
        <div class="side-promo" v-if="boxTotal > 0">
          <div class="sp-top">
            <span class="sp-label">邮箱池健康度</span>
            <span class="sp-pct">{{ healthPct }}%</span>
          </div>
          <div class="sp-val">{{ boxActive.toLocaleString() }} <span class="sp-total">/ {{ boxTotal.toLocaleString() }}</span></div>
          <div class="sp-bar"><div class="sp-fill" :style="{ width: healthPct + '%' }"></div></div>
        </div>
        <router-link to="/" class="sidebar-item" style="margin-bottom:0">
          <span class="si-icon"><ExitOutline /></span>
          返回官网
        </router-link>
      </div>
    </aside>

    <!-- Main -->
    <div class="admin-main">
      <!-- Page Content -->
      <div class="admin-page">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { BarChartOutline, PeopleOutline, AppsOutline, MailOutline, ReceiptOutline, CartOutline, SettingsOutline, ExitOutline } from '@vicons/ionicons5'
import { dashboardApi } from '@/api/dashboard'

/* QQ 群推广：点击复制群号 */
const QQ_GROUP = '1106849765'
const qqCopied = ref(false)
async function copyQqGroup() {
  try {
    await navigator.clipboard.writeText(QQ_GROUP)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = QQ_GROUP
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    ta.remove()
  }
  qqCopied.value = true
  setTimeout(() => { qqCopied.value = false }, 1600)
}

/* 邮箱池健康度：可用邮箱 / 总邮箱 */
const boxActive = ref(0)
const boxTotal = ref(0)
const healthPct = computed(() => boxTotal.value ? Math.round(boxActive.value / boxTotal.value * 100) : 0)
onMounted(async () => {
  try {
    const res = await dashboardApi.get()
    boxActive.value = res.data.mailboxes?.active || 0
    boxTotal.value = res.data.mailboxes?.total || 0
  } catch (e) { /* 加载失败则隐藏卡片 */ }
})
</script>

<style scoped>
.logo-mark {
  position: relative; width: 30px; height: 30px; border-radius: 9px;
  background: linear-gradient(135deg, #5f7cf0 0%, #2b50e0 55%, #1e3cc0 100%);
  display: flex; align-items: center; justify-content: center; flex-shrink: 0;
  box-shadow: 0 4px 12px rgba(43,80,224,.3), inset 0 1px 0 rgba(255,255,255,.35);
}
.logo-em { font-style: normal; color: var(--terra); }
.si-icon { width: 17px; height: 17px; flex-shrink: 0; opacity: .85; display: inline-flex; }
.si-icon svg { width: 100%; height: 100%; }

.router-link-active .si-icon,
.active .si-icon { opacity: 1; }

/* ── Sidebar promo card ── */
.side-promo {
  position: relative; overflow: hidden;
  background: linear-gradient(135deg, #5f7cf0 0%, #2b50e0 60%, #1e3cc0 100%);
  border-radius: 16px; padding: 15px 16px; margin-bottom: 12px;
  box-shadow: 0 8px 20px rgba(43,80,224,.3);
}
.side-promo::after {
  content: ''; position: absolute; width: 110px; height: 110px;
  right: -35px; top: -45px; border-radius: 50%;
  background: radial-gradient(circle, rgba(255,255,255,.22), transparent 70%);
  pointer-events: none;
}
.sp-top { display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px; }
.sp-label { font-size: 11px; font-weight: 600; color: rgba(255,255,255,.75); letter-spacing: .5px; }
.sp-pct { font-size: 11px; font-weight: 800; color: white; }
.sp-val { font-family: 'DM Serif Display', serif; font-size: 22px; color: white; line-height: 1.1; margin-bottom: 10px; font-variant-numeric: tabular-nums; }
.sp-total { font-family: 'DM Sans', sans-serif; font-size: 11px; color: rgba(255,255,255,.55); }
.sp-bar { height: 5px; border-radius: 99px; background: rgba(255,255,255,.22); overflow: hidden; }
.sp-fill { height: 100%; border-radius: 99px; background: white; }

/* ── QQ 群推广卡 ── */
.qq-ad {
  display: flex; align-items: center; gap: 10px; width: 100%;
  padding: 10px 12px; margin-bottom: 12px; border-radius: 14px; cursor: pointer;
  border: 1px solid #bae6fd;
  background: linear-gradient(135deg, #f0f9ff, #e0f2fe);
  font-family: inherit; text-align: left;
  transition: box-shadow .18s ease, border-color .18s ease, transform .12s ease;
}
.qq-ad:hover { border-color: #7dd3fc; box-shadow: 0 4px 14px -3px rgba(2,132,199,.28); }
.qq-ad:active { transform: scale(.98); }
.qq-ad-badge {
  display: inline-flex; align-items: center; justify-content: center;
  height: 24px; padding: 0 7px; border-radius: 7px; flex-shrink: 0;
  background: linear-gradient(135deg, #38bdf8, #0284c7);
  color: #fff; font-size: 11px; font-weight: 800;
}
.qq-ad-body { display: flex; flex-direction: column; line-height: 1.25; min-width: 0; }
.qq-ad-title { font-size: 11px; font-weight: 600; color: #0369a1; }
.qq-ad-num { font-size: 13px; font-weight: 800; color: #0c4a6e; letter-spacing: .04em; font-variant-numeric: tabular-nums; }

</style>
