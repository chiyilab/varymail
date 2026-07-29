<template>
  <div>
    <div class="page-header-row">
      <div>
        <h1 class="page-h1">购买管理</h1>
        <p class="page-sub">共 {{ total }} 条取件权记录</p>
      </div>
    </div>

    <div class="toolbar card">
      <div class="search-bar" style="flex:1;max-width:360px">
        <span class="search-icon"><SearchOutline style="width:15px;height:15px" /></span>
        <input class="input" placeholder="搜索用户、邮箱或服务..." v-model="keyword" />
      </div>
    </div>

    <div class="data-table" style="margin-top:20px">
      <div class="table-wrap" v-if="purchases.length">
        <table>
          <thead>
            <tr>
              <th>用户</th>
              <th>服务</th>
              <th>邮箱</th>
              <th>购买时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in purchases" :key="p.id">
              <td style="font-size:13px;color:var(--text-secondary)">{{ p.user }}</td>
              <td>
                <span class="svc-cell">
                  <span class="svc-logo"><img v-if="p.logo" :src="p.logo" width="16" height="16" alt=""></span>
                  <span class="svc-name">{{ p.service }}</span>
                </span>
              </td>
              <td style="font-family:ui-monospace,monospace;font-size:13px">{{ p.email }}</td>
              <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ p.created_at }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="empty-state" v-else>
        <p style="font-size:15px;font-weight:500">暂无购买记录</p>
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
import UiPagination from '@/components/UiPagination.vue'
import { purchaseApi } from '@/api/purchase'
import message from '@/utils/message'

const keyword = ref('')

const purchases = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10

async function reload() {
  try {
    const res = await purchaseApi.list({
      page: page.value, pageSize,
      keyword: keyword.value.trim(),
    })
    purchases.value = res.data.items || []
    total.value = res.data.total || 0
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  }
}

watch(page, reload)
let searchTimer = null
watch(keyword, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => { page.value === 1 ? reload() : (page.value = 1) }, 300)
})
onMounted(reload)
</script>

<style scoped>
.page-header-row { display:flex; justify-content:space-between; align-items:flex-start; margin-bottom:24px; }
.page-h1 { font-family:'DM Serif Display',serif; font-weight:400; font-size:28px; letter-spacing:-.4px; margin-bottom:4px; }
.page-sub { font-size:14px; color:var(--text-secondary); }

.toolbar { display: flex; align-items: center; gap: 12px; padding: 16px 20px; }

.svc-cell { display: inline-flex; align-items: center; gap: 10px; }
.svc-logo {
  width: 30px; height: 30px; border-radius: 8px;
  background: white; border: 1px solid var(--border);
  display: inline-flex; align-items: center; justify-content: center;
  flex-shrink: 0;
}
.svc-name { font-weight: 600; font-size: 14px; }
</style>
