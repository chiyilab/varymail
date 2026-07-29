<template>
  <div>
    <div class="page-header-row">
      <div>
        <h1 class="page-h1">订单管理</h1>
        <p class="page-sub">共 {{ total }} 笔充值订单</p>
      </div>
    </div>

    <div class="toolbar card">
      <div class="search-bar" style="flex:1;max-width:360px">
        <span class="search-icon"><SearchOutline style="width:15px;height:15px" /></span>
        <input class="input" placeholder="搜索订单号或用户名..." v-model="keyword" />
      </div>
      <UiSelect style="width:140px" v-model="statusFilter" :options="[
        { label: '全部状态', value: '' },
        { label: '已支付', value: 'paid' },
        { label: '待支付', value: 'pending' },
        { label: '已取消', value: 'cancelled' },
      ]" />
      <UiSelect style="width:140px" v-model="methodFilter" :options="[
        { label: '全部方式', value: '' },
        { label: '后台充值', value: 'admin' },
        { label: '在线支付', value: 'online' },
      ]" />
    </div>

    <div class="data-table" style="margin-top:20px">
      <div class="table-wrap" v-if="orders.length">
        <table>
          <thead>
            <tr>
              <th>订单号</th>
              <th>用户名</th>
              <th>下单时间</th>
              <th>支付时间</th>
              <th>金额</th>
              <th>充值方式</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="o in orders" :key="o.id">
              <td style="font-family:ui-monospace,monospace;font-size:13px;font-weight:600">{{ o.id }}</td>
              <td style="font-size:13px;color:var(--text-secondary)">{{ o.user }}</td>
              <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ o.created_at }}</td>
              <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ o.paid_at || '-' }}</td>
              <td style="font-size:13px;font-variant-numeric:tabular-nums">¥{{ o.amount.toFixed(2) }}</td>
              <td style="font-size:13px;color:var(--text-secondary)">{{ o.method === 'admin' ? '后台充值' : '在线支付' }}</td>
              <td>
                <span class="ord-badge" :class="o.status">{{ statusText(o.status) }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="empty-state" v-else>
        <p style="font-size:15px;font-weight:500">暂无订单数据</p>
      </div>

      <div class="pagination" v-if="total">
        <UiPagination v-model:page="page" :total="total" :page-size="pageSize" />
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { SearchOutline } from '@vicons/ionicons5'
import UiSelect from '@/components/UiSelect.vue'
import UiPagination from '@/components/UiPagination.vue'
import { orderApi } from '@/api/order'
import message from '@/utils/message'

const keyword = ref('')
const statusFilter = ref('')
const methodFilter = ref('')

const orders = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10

async function reload() {
  try {
    const res = await orderApi.list({
      page: page.value, pageSize,
      keyword: keyword.value.trim(),
      status: statusFilter.value,
      method: methodFilter.value,
    })
    orders.value = res.data.items || []
    total.value = res.data.total || 0
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  }
}

watch(page, reload)
let searchTimer = null
watch([keyword, statusFilter, methodFilter], () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => { page.value === 1 ? reload() : (page.value = 1) }, 300)
})
onMounted(reload)

function statusText(v) { return v === 'paid' ? '已支付' : v === 'pending' ? '待支付' : '已取消' }

</script>

<style scoped>
.page-header-row { display:flex; justify-content:space-between; align-items:flex-start; margin-bottom:24px; }
.page-h1 { font-family:'DM Serif Display',serif; font-weight:400; font-size:28px; letter-spacing:-.4px; margin-bottom:4px; }
.page-sub { font-size:14px; color:var(--text-secondary); }

.toolbar { display: flex; align-items: center; gap: 12px; padding: 16px 20px; }

.ord-badge {
  font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 999px;
  background: var(--sage-soft); color: var(--sage);
}
.ord-badge.pending { background: rgba(232,164,23,.14); color: #c98c10; }
.ord-badge.cancelled { background: rgba(214,69,56,.12); color: #c2382a; }


</style>
