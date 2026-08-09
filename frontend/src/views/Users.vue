<template>
  <div>
    <!-- Header -->
    <div class="page-header-row">
      <div>
        <h1 class="page-h1">用户管理</h1>
        <p class="page-sub">共 {{ store.total }} 位用户</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">
        <span>＋</span> 新建用户
      </button>
    </div>

    <!-- Toolbar -->
    <div class="toolbar card">
      <div class="search-bar" style="flex:1;max-width:360px">
        <span class="search-icon"><SearchOutline style="width:15px;height:15px" /></span>
        <input
          class="input"
          placeholder="搜索用户名或邮箱..."
          v-model="searchVal"
          @input="onSearch"
        />
      </div>
      <UiSelect style="width:140px" v-model="statusFilter" @change="onFilterChange" :options="[
        { label: '全部状态', value: '' },
        { label: '活跃', value: 'active' },
        { label: '停用', value: 'inactive' },
      ]" />
      <UiSelect style="width:140px" v-model="roleFilter" :options="[
        { label: '全部角色', value: '' },
        { label: '管理员', value: 'admin' },
        { label: '普通用户', value: 'user' },
      ]" />
    </div>

    <!-- Table -->
    <div class="data-table" style="margin-top:20px">
      <!-- Loading -->
      <div class="loading-wrap" v-if="store.loading">
        <div class="spinner"></div>
      </div>

      <!-- Table Content -->
      <template v-else>
        <div class="table-wrap" v-if="filteredUsers.length">
          <table>
            <thead>
              <tr>
                <th style="width:48px">
                  <input type="checkbox" v-model="allSelected" @change="toggleAll" class="check-box"/>
                </th>
                <th>用户名</th>
                <th>邮箱</th>
                <th>角色</th>
                <th>余额</th>
                <th>累计充值</th>
                <th>注册时间</th>
                <th>最近登录</th>
                <th>登录 IP</th>
                <th>状态</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="user in filteredUsers" :key="user.id">
                <td>
                  <input type="checkbox" :value="user.id" v-model="selected" class="check-box"/>
                </td>
                <td>
                  <div style="font-weight:600;font-size:14px">{{ user.name }}</div>
                </td>
                <td style="color:var(--text-secondary);font-size:13px">{{ user.email }}</td>
                <td>
                  <span class="badge" :class="'badge-'+user.role">
                    {{ user.role === 'admin' ? '管理员' : '普通用户' }}
                  </span>
                </td>
                <td style="font-size:13px;font-weight:600;color:var(--terra);font-variant-numeric:tabular-nums">¥{{ (user.recharged ?? 0).toFixed(2) }}</td>
                <td style="font-size:13px;font-variant-numeric:tabular-nums">¥{{ (user.total_recharged ?? 0).toFixed(2) }}</td>
                <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ formatDateTime(user.created_at) }}</td>
                <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ formatDateTime(user.last_login_at) }}</td>
                <td style="color:var(--text-muted);font-size:13px;font-family:ui-monospace,monospace">{{ user.last_login_ip || '-' }}</td>
                <td>
                  <span class="badge" :class="'badge-'+user.status">
                    {{ user.status === 'active' ? '活跃' : '停用' }}
                  </span>
                </td>
                <td>
                  <div style="display:flex;gap:6px">
                    <button class="action-btn recharge" @click="openRecharge(user)" title="充值">
                      <WalletOutline style="width:14px;height:14px;color:var(--sage)" />
                    </button>
                    <button class="action-btn edit" @click="openEdit(user)" title="编辑">
                      <CreateOutline style="width:14px;height:14px;color:var(--terra)" />
                    </button>
                    <button class="action-btn delete" @click="confirmDelete(user)" title="删除">
                      <TrashOutline style="width:14px;height:14px;color:var(--red)" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Empty -->
        <div class="empty-state" v-else>
          <div class="empty-icon"><PersonOutline style="width:38px;height:38px;color:var(--ink-4)" /></div>
          <p style="font-size:15px;font-weight:500">暂无用户数据</p>
          <p style="font-size:13px;color:var(--text-muted);margin-top:6px">请先添加用户或检查后端服务</p>
        </div>

        <!-- Pagination -->
        <div class="pagination" v-if="store.total > 0">
          <UiPagination :page="store.pagination.page" :total="store.total" :page-size="store.pagination.page_size" @update:page="store.setPage" />
        </div>
      </template>
    </div>

    <!-- Batch actions -->
    <div class="batch-bar" v-if="selected.length">
      <span>已选择 {{ selected.length }} 项</span>
      <button class="btn btn-ghost" @click="selected=[]">取消</button>
      <button class="btn btn-danger" @click="batchDelete">批量删除</button>
    </div>

    <!-- Create/Edit Modal -->
    <div class="modal-overlay" v-if="showModal" @click.self="closeModal">
      <div class="modal">
        <div class="modal-header">
          <span class="modal-title">{{ isEdit ? '编辑用户' : '新建用户' }}</span>
          <button class="modal-close" @click="closeModal"><CloseOutline /></button>
        </div>
        <form @submit.prevent="submitForm">
          <div class="form-group" v-if="!isEdit">
            <label class="form-label">用户名 *</label>
            <input class="input" v-model="form.name" placeholder="请输入用户名" required/>
          </div>
          <div class="form-group" v-if="!isEdit">
            <label class="form-label">邮箱 *</label>
            <input class="input" v-model="form.email" type="email" placeholder="请输入邮箱" required/>
          </div>
          <div v-if="!isEdit" style="display:grid;grid-template-columns:1fr 1fr;gap:16px">
            <div class="form-group">
              <label class="form-label">初始密码 *</label>
              <input class="input" v-model="form.password" type="password" placeholder="至少 8 位" minlength="8" required/>
            </div>
            <div class="form-group">
              <label class="form-label">初始金额 (元)</label>
              <input class="input" v-model.number="form.recharged" type="number" min="0" step="0.01" placeholder="默认 0"/>
            </div>
          </div>
          <div :style="isEdit ? '' : 'display:grid;grid-template-columns:1fr 1fr;gap:16px'">
            <div class="form-group" v-if="!isEdit">
              <label class="form-label">角色</label>
              <UiSelect v-model="form.role" :options="[
                { label: '普通用户', value: 'user' },
                { label: '管理员', value: 'admin' },
              ]" />
            </div>
            <div class="form-group">
              <label class="form-label">状态</label>
              <UiSelect v-model="form.status" :options="[
                { label: '活跃', value: 'active' },
                { label: '停用', value: 'inactive' },
              ]" />
            </div>
          </div>
          <div class="form-actions">
            <button type="button" class="btn btn-secondary" @click="closeModal">取消</button>
            <button type="submit" class="btn btn-primary" :disabled="submitting">
              {{ submitting ? '提交中...' : (isEdit ? '保存修改' : '创建用户') }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Recharge Modal -->
    <div class="modal-overlay" v-if="showRecharge" @click.self="showRecharge=false">
      <div class="modal" style="width:420px">
        <div class="modal-header">
          <span class="modal-title">手动充值</span>
          <button class="modal-close" @click="showRecharge=false"><CloseOutline /></button>
        </div>
        <form @submit.prevent="submitRecharge">
          <div class="form-group">
            <label class="form-label">充值用户</label>
            <div class="rc-user">
              <div class="avatar" :style="{background: getAvatarBg(rechargeTarget?.name)}">
                {{ rechargeTarget?.name?.charAt(0)?.toUpperCase() }}
              </div>
              <div>
                <div style="font-weight:600;font-size:14px">{{ rechargeTarget?.name }}</div>
                <div style="font-size:12px;color:var(--text-muted)">{{ rechargeTarget?.email }}</div>
              </div>
            </div>
          </div>
          <div class="form-group">
            <label class="form-label">充值金额 (元) *</label>
            <input class="input" v-model.number="rechargeForm.amount" type="number" min="0.01" step="0.01" placeholder="请输入充值金额" required
              @input="rechargeForm.amount = moneyInput($event)"/>
          </div>
          <div class="form-actions">
            <button type="button" class="btn btn-secondary" @click="showRecharge=false">取消</button>
            <button type="submit" class="btn btn-primary" :disabled="recharging">{{ recharging ? '充值中...' : '确认充值' }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- Delete Confirm Modal -->
    <div class="modal-overlay" v-if="showDelete" @click.self="showDelete=false">
      <div class="modal" style="width:400px">
        <div class="modal-header">
          <span class="modal-title">确认删除</span>
          <button class="modal-close" @click="showDelete=false"><CloseOutline /></button>
        </div>
        <p style="color:var(--text-secondary);line-height:1.7">
          确定要删除用户 <strong style="color:var(--text-primary)">{{ deleteTarget?.name }}</strong> 吗？
          此操作不可撤销。
        </p>
        <div class="form-actions">
          <button class="btn btn-secondary" @click="showDelete=false">取消</button>
          <button class="btn btn-danger" @click="doDelete" :disabled="submitting">
            {{ submitting ? '删除中...' : '确认删除' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useUserStore } from '@/stores/user'
import { userApi } from '@/api/user'
import message from '@/utils/message'
import { trimMoney, moneyInput } from '@/utils/money'
import { SearchOutline, CreateOutline, TrashOutline, PersonOutline, WalletOutline, CloseOutline } from '@vicons/ionicons5'
import UiSelect from '@/components/UiSelect.vue'
import UiPagination from '@/components/UiPagination.vue'

const store = useUserStore()

// Filters
const searchVal = ref('')
const statusFilter = ref('')
const roleFilter = ref('')

let searchTimer = null
function onSearch() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => store.setSearch(searchVal.value), 400)
}
function onFilterChange() {
  store.setStatusFilter(statusFilter.value)
}

const filteredUsers = computed(() => {
  if (!roleFilter.value) return store.users
  return store.users.filter(u => u.role === roleFilter.value)
})

// Selection
const selected = ref([])
const allSelected = ref(false)
function toggleAll() {
  selected.value = allSelected.value ? store.users.map(u => u.id) : []
}

// Avatar
const avatarColors = ['rgba(43,80,224,0.14)', 'rgba(14,147,211,0.14)', 'rgba(23,160,94,0.14)', 'rgba(95,124,240,0.16)', 'rgba(232,164,23,0.16)']
function getAvatarBg(name) {
  return avatarColors[(name?.charCodeAt(0) || 0) % avatarColors.length]
}
function formatDate(d) {
  if (!d) return '-'
  return new Date(d).toLocaleDateString('zh-CN', {
    timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit',
  }).replace(/\//g, '-')
}
function formatDateTime(d) {
  if (!d) return '-'
  return new Date(d).toLocaleString('zh-CN', {
    timeZone: 'Asia/Shanghai', hourCycle: 'h23',
    year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit',
  }).replace(/\//g, '-')
}

// Modal
const showModal = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const submitting = ref(false)
const form = ref({ name: '', email: '', password: '', recharged: null, role: 'user', status: 'active' })

function openCreate() {
  isEdit.value = false
  editId.value = null
  form.value = { name: '', email: '', password: '', recharged: null, role: 'user', status: 'active' }
  showModal.value = true
}
function openEdit(user) {
  isEdit.value = true
  editId.value = user.id
  form.value = { name: user.name, email: user.email, role: user.role, status: user.status }
  showModal.value = true
}
function closeModal() { showModal.value = false }

async function submitForm() {
  submitting.value = true
  try {
    if (isEdit.value) {
      // 编辑仅允许改状态
      await store.updateUser(editId.value, { status: form.value.status })
    } else {
      await store.createUser({ ...form.value, recharged: form.value.recharged || 0 })
    }
    closeModal()
  } catch (e) {
    message.error(e.response?.data?.message || '操作失败，请重试')
  } finally {
    submitting.value = false
  }
}

// Recharge
const showRecharge = ref(false)
const rechargeTarget = ref(null)
const rechargeForm = ref({ amount: null })
const recharging = ref(false)
function openRecharge(user) {
  rechargeTarget.value = user
  rechargeForm.value = { amount: null }
  showRecharge.value = true
}
async function submitRecharge() {
  const amount = trimMoney(rechargeForm.value.amount)
  if (!(amount >= 0.01)) {
    message.error('充值金额不可以小于 0.01')
    return
  }
  rechargeForm.value.amount = amount
  recharging.value = true
  try {
    const res = await userApi.recharge(rechargeTarget.value.id, amount)
    rechargeTarget.value.recharged = res.data.recharged
    showRecharge.value = false
    message.success('充值成功')
  } catch (e) {
    message.error(e.response?.data?.message || '充值失败')
  } finally {
    recharging.value = false
  }
}

// Delete
const showDelete = ref(false)
const deleteTarget = ref(null)
function confirmDelete(user) {
  deleteTarget.value = user
  showDelete.value = true
}
async function doDelete() {
  submitting.value = true
  try {
    await store.deleteUser(deleteTarget.value.id)
    showDelete.value = false
  } finally {
    submitting.value = false
  }
}
async function batchDelete() {
  const results = await Promise.allSettled(selected.value.map((id) => userApi.deleteUser(id)))
  const ok = results.filter((r) => r.status === 'fulfilled').length
  const fail = results.length - ok
  selected.value = []
  await store.fetchUsers()
  await store.fetchStats()
  if (fail === 0) message.success(`已删除 ${ok} 个用户`)
  else if (ok === 0) message.error(`删除失败 ${fail} 个`)
  else message.error(`已删除 ${ok} 个，失败 ${fail} 个`)
}

onMounted(() => store.fetchUsers())
</script>

<style scoped>
.page-header-row { display:flex; justify-content:space-between; align-items:flex-start; margin-bottom:24px; }
.page-h1 { font-family:'DM Serif Display',serif; font-weight:400; font-size:28px; letter-spacing:-.4px; margin-bottom:4px; }
.page-sub { font-size:14px; color:var(--text-secondary); }

.toolbar {
  display: flex; align-items: center; gap: 12px;
  padding: 16px 20px;
}

.check-box {
  appearance: none;
  -webkit-appearance: none;
  width: 17px; height: 17px;
  border: 1.5px solid var(--border-2);
  border-radius: 5px;
  background: white;
  cursor: pointer;
  display: inline-block;
  vertical-align: middle;
  position: relative;
  transition: var(--t);
}
.check-box:hover { border-color: var(--terra); box-shadow: 0 0 0 3px var(--terra-soft); }
.check-box:checked {
  background: var(--terra);
  border-color: var(--terra);
}
.check-box:checked::after {
  content: '';
  position: absolute;
  left: 50%; top: 50%;
  width: 4px; height: 8px;
  border: solid white;
  border-width: 0 2px 2px 0;
  transform: translate(-50%, -50%) rotate(45deg);
}

.action-btn {
  width: 30px; height: 30px; border-radius: 6px;
  border: 1px solid var(--border);
  background: transparent; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  font-size: 14px; transition: var(--transition);
}
.action-btn.edit:hover { background: rgba(99,102,241,0.1); border-color: rgba(99,102,241,0.4); }
.action-btn.recharge:hover { background: rgba(23,160,94,0.1); border-color: rgba(23,160,94,0.4); }

.rc-user {
  display: flex; align-items: center; gap: 10px;
  padding: 10px 12px; background: var(--cream-2);
  border: 1px solid var(--border); border-radius: var(--r-s);
}
.action-btn.delete:hover { background: rgba(239,68,68,0.1); border-color: rgba(239,68,68,0.4); }

.batch-bar {
  position: fixed; bottom: 24px; left: calc(50% + var(--sidebar-w) / 2); transform: translateX(-50%);
  display: flex; align-items: center; gap: 12px;
  background: white; border: 1px solid var(--border);
  padding: 12px 24px; border-radius: 40px;
  box-shadow: var(--sh3);
  font-size: 14px; font-weight: 500;
  animation: batchSlideUp 0.2s ease;
}
/* 独立 keyframes：动画的 transform 需保留水平居中的 translateX(-50%) */
@keyframes batchSlideUp {
  from { transform: translate(-50%, 18px); opacity: 0; }
  to { transform: translate(-50%, 0); opacity: 1; }
}

.btn-danger {
  background: rgba(239,68,68,0.15);
  color: var(--red); border: 1px solid rgba(239,68,68,0.3);
}
.btn-danger:hover { background: rgba(239,68,68,0.25); }

.avatar {
  width: 34px; height: 34px; border-radius: 50%;
  display: flex; align-items: center; justify-content: center;
  font-size: 13px; font-weight: 700;
}

.empty-icon { font-size: 40px; margin-bottom: 12px; }
</style>

