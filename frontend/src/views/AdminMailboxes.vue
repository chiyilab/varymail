<template>
  <div>
    <div class="page-header-row">
      <div>
        <h1 class="page-h1">邮箱管理</h1>
        <p class="page-sub">共 {{ total }} 个邮箱</p>
      </div>
      <button class="btn btn-primary" @click="openImport">
        <span>＋</span> 批量导入邮箱
      </button>
    </div>

    <div class="toolbar card">
      <div class="search-bar" style="flex:1;max-width:360px">
        <span class="search-icon"><SearchOutline style="width:15px;height:15px" /></span>
        <input class="input" placeholder="搜索邮箱地址..." v-model="keyword" @keyup.enter="reload" />
      </div>
      <UiSelect style="width:140px" v-model="statusFilter" :options="[
        { label: '全部状态', value: '' },
        { label: '验证中', value: 'validating' },
        { label: '正常', value: 'active' },
        { label: '失效', value: 'expired' },
      ]" />
    </div>

    <div class="data-table" style="margin-top:20px">
      <div class="table-wrap" v-if="boxes.length">
        <table>
          <thead>
            <tr>
              <th style="width:48px">
                <input type="checkbox" v-model="allSelected" @change="toggleAll" class="check-box"/>
              </th>
              <th>邮箱地址</th>
              <th>服务数量</th>
              <th>创建时间</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="b in boxes" :key="b.id">
              <td>
                <input type="checkbox" :value="b.id" v-model="selected" class="check-box"/>
              </td>
              <td style="font-weight:600;font-size:14px;font-family:ui-monospace,monospace">{{ b.email }}</td>
              <td style="font-size:13px;font-weight:600;color:var(--terra);font-variant-numeric:tabular-nums">{{ b.services?.length || 0 }}/{{ serviceTotal }}</td>
              <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ b.created_at }}</td>
              <td>
                <span class="badge" :class="statusClass(b.status)">{{ statusText(b.status) }}</span>
              </td>
              <td>
                <div style="display:flex;gap:6px">
                  <button class="action-btn view" v-if="b.status === 'active'" @click="openMessages(b)" title="取件">
                    <MailOutline style="width:14px;height:14px;color:var(--sage)" />
                  </button>
                  <button class="action-btn view" v-if="b.services?.length" @click="openBoxServices(b)" title="已购服务">
                    <PricetagsOutline style="width:14px;height:14px;color:var(--terra)" />
                  </button>
                  <button class="action-btn delete" @click="confirmDelete(b)" title="删除">
                    <TrashOutline style="width:14px;height:14px;color:var(--red)" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="empty-state" v-else>
        <p style="font-size:15px;font-weight:500">暂无邮箱数据</p>
        <p style="font-size:13px;color:var(--text-muted);margin-top:6px">点击右上角「批量导入邮箱」添加</p>
      </div>

      <div class="pagination" v-if="total">
        <UiPagination v-model:page="page" :total="total" :page-size="pageSize" />
      </div>
    </div>

    <!-- Batch actions -->
    <div class="batch-bar" v-if="selected.length">
      <span>已选择 {{ selected.length }} 项</span>
      <button class="btn btn-ghost" @click="selected=[]">取消</button>
      <button class="btn btn-danger" @click="batchDelete">批量删除</button>
    </div>

    <!-- Import Modal -->
    <div class="modal-overlay" v-if="showImport" @click.self="showImport=false">
      <div class="modal" style="width:560px">
        <div class="modal-header">
          <span class="modal-title">批量导入邮箱</span>
          <button class="modal-close" @click="showImport=false"><CloseOutline /></button>
        </div>
        <p class="imp-hint">每行一个，重复 email 自动跳过，格式：<br>
          <code class="imp-code">someone@outlook.com----密码----client_id----refresh_token</code>
        </p>
        <textarea
          class="input imp-textarea"
          v-model="importText"
          :class="{ dragover: dragging }"
          placeholder="在此粘贴内容，或直接把 txt 文件拖到这里 ..."
          @dragover.prevent="dragging = true"
          @dragleave="dragging = false"
          @drop.prevent="onDrop"
        ></textarea>
        <div class="imp-foot">
          <span class="imp-count">已识别 <strong>{{ parsedEntries.length }}</strong> 个邮箱</span>
          <button type="button" class="btn btn-ghost" @click="$refs.fileInput.click()">从文件读取</button>
          <input ref="fileInput" type="file" accept=".txt,text/plain" style="display:none" @change="onFilePick"/>
        </div>
        <div class="imp-svc" :class="{ open: svcOpen }" ref="svcRoot">
          <label class="imp-svc-label">已注册服务（可选，应用于本次导入的全部邮箱）</label>
          <button type="button" class="input svc-trigger" @click="svcOpen = !svcOpen">
            <span class="svc-trigger-label" :class="{ placeholder: !importServices.length }">
              {{ importServices.length ? importServices.join('、') : '未注册任何服务' }}
            </span>
            <ChevronDownOutline class="svc-arrow" />
          </button>
          <Transition name="svc-pop">
            <ul class="svc-menu" v-if="svcOpen">
              <li v-for="s in allServices" :key="s.id" class="svc-option" @click="toggleImportService(s.name)">
                <input type="checkbox" class="check-box" :checked="importServices.includes(s.name)" style="pointer-events:none" tabindex="-1" />
                <span class="svc-logo">
                  <img v-if="s.logo" :src="s.logo" alt="">
                  <span v-else>{{ s.name?.[0]?.toUpperCase() }}</span>
                </span>
                <span class="svc-name">{{ s.name }}</span>
              </li>
              <li class="svc-empty" v-if="!allServices.length">暂无服务</li>
            </ul>
          </Transition>
        </div>
        <div class="form-actions">
          <button type="button" class="btn btn-secondary" @click="showImport=false">取消</button>
          <button type="button" class="btn btn-primary" :disabled="!parsedEntries.length || importing" @click="doImport">
            {{ importing ? '导入中…' : `导入 ${parsedEntries.length} 个邮箱` }}
          </button>
        </div>
      </div>
    </div>

    <!-- 取件弹窗（样式与用户端收件箱一致） -->
    <div class="mail-mask" v-if="msgTarget" @click.self="closeMessages">
      <div class="mail-modal">
        <div class="mail-head">
          <div>
            <div class="mail-title">
              <span class="m-icon"><MailOutline style="width:15px;height:15px" /></span>
              {{ msgTarget.email }}
            </div>
            <div class="mail-sub">收件箱 · 全部邮件（含垃圾箱）</div>
          </div>
          <div class="mail-head-actions">
            <UiCombobox
              class="sender-combobox"
              v-model="msgSender"
              :options="serviceOptions"
              placeholder="全部服务"
              search-placeholder="搜索服务..."
              @change="reloadMessages"
            />
            <button class="btn btn-outline mail-close" @click="closeMessages">关闭</button>
          </div>
        </div>
        <div class="mail-body">
          <div class="mail-list" ref="listEl" @scroll="onListScroll">
            <div
              class="mail-item"
              v-for="(m, i) in messages"
              :key="m.id"
              :class="{ active: i === msgSelected }"
              @click="selectMsg(i)"
            >
              <div class="mi-from">{{ m.from_name || m.from }}</div>
              <div class="mi-subject">{{ m.subject || '(无主题)' }}</div>
              <div class="mi-time">{{ fmtTime(m.received_at) }}</div>
            </div>
            <div class="mail-empty" v-if="!messages.length && !msgLoading">暂无邮件</div>
            <div class="mail-foot" v-if="msgLoading">加载中…</div>
            <div class="mail-foot" v-else-if="messages.length && !msgHasMore">没有更多了</div>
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

    <!-- Delete Confirm Modal -->
    <div class="modal-overlay" v-if="showDelete" @click.self="showDelete=false">
      <div class="modal" style="width:400px">
        <div class="modal-header">
          <span class="modal-title">确认删除</span>
          <button class="modal-close" @click="showDelete=false"><CloseOutline /></button>
        </div>
        <p style="color:var(--text-secondary);line-height:1.7">
          确定要删除邮箱 <strong style="color:var(--text-primary)">{{ deleteTarget?.email }}</strong> 吗？
          此操作不可撤销。
        </p>
        <div class="form-actions">
          <button class="btn btn-secondary" @click="showDelete=false">取消</button>
          <button class="btn btn-danger" @click="doDelete">确认删除</button>
        </div>
      </div>
    </div>

    <!-- 已购服务弹窗 -->
    <div class="modal-overlay" v-if="svcTarget" @click.self="svcTarget=null">
      <div class="modal" style="width:420px">
        <div class="modal-header">
          <span class="modal-title">已购服务</span>
          <button class="modal-close" @click="svcTarget=null"><CloseOutline /></button>
        </div>
        <div class="box-svc-list">
          <div class="box-svc-item" v-for="s in boxServices" :key="s.name">
            <span class="box-svc-logo">
              <img v-if="s.logo" :src="s.logo" alt="">
              <span v-else>{{ s.name?.[0]?.toUpperCase() }}</span>
            </span>
            <span class="box-svc-name">{{ s.name }}</span>
            <span class="box-svc-tag">已开通</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { SearchOutline, TrashOutline, MailOutline, CloseOutline, PricetagsOutline, ChevronDownOutline } from '@vicons/ionicons5'
import UiSelect from '@/components/UiSelect.vue'
import UiCombobox from '@/components/UiCombobox.vue'
import UiPagination from '@/components/UiPagination.vue'
import { mailboxApi } from '@/api/mailbox'
import { serviceApi } from '@/api/service'
import message from '@/utils/message'
import { openSSE } from '@/utils/sse'
import { sanitizeMailHtml } from '@/utils/sanitize'

const keyword = ref('')
const statusFilter = ref('')

const boxes = ref([])
const total = ref(0)
const serviceTotal = ref(0)
const page = ref(1)
const pageSize = 10

async function reload() {
  try {
    const res = await mailboxApi.list({
      page: page.value, pageSize,
      keyword: keyword.value.trim(), status: statusFilter.value,
    })
    boxes.value = res.data.items || []
    total.value = res.data.total || 0
    serviceTotal.value = res.data.service_total || 0
    syncStatusStream()
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  }
}

watch(page, reload)
watch([keyword, statusFilter], () => { page.value === 1 ? reload() : (page.value = 1) })
onMounted(reload)

// 已购服务详情按邮箱按需加载（GET /api/mailboxes/:id/services），
// 打开收件箱/已购服务弹窗时才请求，页面打开不调服务接口
const services = ref([])
let servicesForId = null
async function loadBoxServices(id) {
  if (servicesForId === id) return
  services.value = []
  try {
    const res = await mailboxApi.services(id)
    services.value = res.data || []
    servicesForId = id
  } catch (e) {
    // 加载失败不阻断邮箱管理，下拉仅留「全部」
  }
}

// 发件人过滤的服务下拉（可搜索），选中后按该服务的发件邮箱让后端过滤
const serviceOptions = computed(() => [
  { label: '全部服务', value: '' },
  ...services.value
    .filter(s => s.sender_email)
    .map(s => ({ label: s.name, value: s.sender_email })),
])

// 已购服务弹窗
const svcTarget = ref(null)
const boxServices = computed(() => services.value)
function openBoxServices(b) {
  svcTarget.value = b
  loadBoxServices(b.id)
}

// 验证状态 SSE：当前页有「验证中」才开，逐条推送即时更新，全部出结果/翻页/离开即断开
let statusEs = null
function syncStatusStream() {
  closeStatusStream()
  const ids = boxes.value.filter(b => b.status === 'validating').map(b => b.id)
  if (!ids.length) return
  statusEs = openSSE(mailboxApi.statusStreamUrl(ids), {
    mailbox(data) {
      try {
        const m = JSON.parse(data)
        const row = boxes.value.find(b => b.id === m.id)
        if (row) {
          row.status = m.status
          row.last_check_at = m.last_check_at
        }
        if (!boxes.value.some(b => b.status === 'validating')) closeStatusStream()
      } catch { /* 忽略非法数据 */ }
    },
    done: closeStatusStream,
  }, closeStatusStream)
}
function closeStatusStream() {
  if (statusEs) {
    statusEs.close()
    statusEs = null
  }
}
onBeforeUnmount(closeStatusStream)

function statusText(s) {
  return s === 'active' ? '正常' : s === 'expired' ? '失效' : '验证中'
}
function statusClass(s) {
  return s === 'active' ? 'badge-active' : s === 'expired' ? 'badge-inactive' : 'badge-pending'
}

// Selection
const selected = ref([])
const allSelected = ref(false)
function toggleAll() {
  selected.value = allSelected.value ? boxes.value.map(b => b.id) : []
}
async function batchDelete() {
  try {
    const res = await mailboxApi.batchDelete(selected.value)
    selected.value = []
    allSelected.value = false
    await reload()
    message.success(`已删除 ${res.data.deleted} 个邮箱`)
  } catch (e) {
    message.error(e.response?.data?.message || '删除失败')
  }
}

// 批量导入
const showImport = ref(false)
const importText = ref('')
const dragging = ref(false)
const importing = ref(false)

// 已注册服务多选：导入时给本批邮箱统一打上已注册的服务
const allServices = ref([])
const importServices = ref([])
const svcOpen = ref(false)
const svcRoot = ref(null)
async function loadAllServices() {
  try {
    const res = await serviceApi.list({ page: 1, pageSize: 100 })
    allServices.value = res.data?.items || []
  } catch { /* 服务加载失败不阻断导入 */ }
}
function toggleImportService(name) {
  const i = importServices.value.indexOf(name)
  i >= 0 ? importServices.value.splice(i, 1) : importServices.value.push(name)
}
function onSvcClickOutside(e) {
  if (svcRoot.value && !svcRoot.value.contains(e.target)) svcOpen.value = false
}
onMounted(() => document.addEventListener('click', onSvcClickOutside))
onBeforeUnmount(() => document.removeEventListener('click', onSvcClickOutside))

const parsedEntries = computed(() => {
  const seen = new Set()
  const out = []
  for (const line of importText.value.split(/\r?\n/)) {
    const parts = line.trim().split('----')
    const email = (parts[0] || '').trim()
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) continue
    if (seen.has(email.toLowerCase())) continue
    seen.add(email.toLowerCase())
    out.push({ email, password: parts[1] || '', client_id: parts[2] || '', refresh_token: parts[3] || '' })
  }
  return out
})

function openImport() {
  importText.value = ''
  dragging.value = false
  importServices.value = []
  svcOpen.value = false
  showImport.value = true
  loadAllServices()
}
function readFile(file) {
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    importText.value = importText.value
      ? importText.value.replace(/\s*$/, '\n') + reader.result
      : reader.result
  }
  reader.readAsText(file)
}
function onDrop(e) {
  dragging.value = false
  readFile(e.dataTransfer?.files?.[0])
}
function onFilePick(e) {
  readFile(e.target.files?.[0])
  e.target.value = ''
}
async function doImport() {
  importing.value = true
  try {
    const res = await mailboxApi.import(parsedEntries.value, importServices.value)
    showImport.value = false
    message.success(`导入 ${res.data.imported} 个，跳过 ${res.data.skipped} 个，正在验证有效性`)
    // 不重查列表：最新导入的插到最前面，原有行往后排，超出一页截断；总数直接加上导入数
    const items = res.data.items || []
    if (page.value === 1 && !keyword.value.trim() && !statusFilter.value) {
      const ids = new Set(items.map(m => m.id))
      boxes.value = [...items, ...boxes.value.filter(b => !ids.has(b.id))].slice(0, pageSize)
      total.value += res.data.imported
      selected.value = []
      allSelected.value = false
      syncStatusStream()
    } else if (keyword.value.trim() || statusFilter.value) {
      // 带过滤时清空过滤，watcher 会回第 1 页重查
      keyword.value = ''
      statusFilter.value = ''
    } else {
      page.value = 1
    }
  } catch (e) {
    message.error(e.response?.data?.message || '导入失败')
  } finally {
    importing.value = false
  }
}

// 取件（两栏收件箱，滚动分页，样式同用户端）
const msgTarget = ref(null)
const messages = ref([])
const msgSender = ref('')
const msgPage = ref(0)
const msgHasMore = ref(false)
const msgLoading = ref(false)
const msgSelected = ref(-1)
const detail = ref(null)
const detailLoading = ref(false)
const listEl = ref(null)

function openMessages(b) {
  msgTarget.value = b
  msgSender.value = ''
  loadBoxServices(b.id)
  reloadMessages()
}
function closeMessages() {
  closeStream()
  msgTarget.value = null
  msgSender.value = ''
  messages.value = []
  detail.value = null
}
// 重新查询（发件人过滤变化或首次打开）：清空后加载第一页
function reloadMessages() {
  messages.value = []
  detail.value = null
  msgSelected.value = -1
  msgPage.value = 0
  msgHasMore.value = true
  loadMore(true)
  openStream()
}

// SSE 实时监听新邮件：弹窗打开 / 切换服务时重开（带 sender 过滤），关闭时断开，状态不保留
let es = null
function openStream() {
  closeStream()
  if (!msgTarget.value) return
  es = openSSE(mailboxApi.streamUrl(msgTarget.value.id, msgSender.value.trim()), {
    mail(data) {
      try {
        const m = JSON.parse(data)
        if (!m.id || messages.value.some(x => x.id === m.id)) return
        messages.value.unshift(m)
        if (msgSelected.value >= 0) msgSelected.value++
      } catch { /* 忽略非法数据 */ }
    },
  })
}
function closeStream() {
  if (es) {
    es.close()
    es = null
  }
}
onBeforeUnmount(closeStream)
async function loadMore(selectFirst = false) {
  if (msgLoading.value || !msgHasMore.value) return
  msgLoading.value = true
  const next = msgPage.value + 1
  try {
    const res = await mailboxApi.messages(msgTarget.value.id, {
      page: next, pageSize: 20, sender: msgSender.value.trim(),
    })
    messages.value.push(...(res.data.items || []))
    msgHasMore.value = !!res.data.has_more
    msgPage.value = next
    if (selectFirst && messages.value.length) selectMsg(0)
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
  const m = messages.value[i]
  if (!m) return
  detail.value = null
  detailLoading.value = true
  try {
    const res = await mailboxApi.message(msgTarget.value.id, m.id)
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

const showDelete = ref(false)
const deleteTarget = ref(null)
function confirmDelete(b) {
  deleteTarget.value = b
  showDelete.value = true
}
async function doDelete() {
  try {
    await mailboxApi.remove(deleteTarget.value.id)
    showDelete.value = false
    await reload()
    message.success('已删除')
  } catch (e) {
    message.error(e.response?.data?.message || '删除失败')
  }
}
</script>

<style scoped>
.page-header-row { display:flex; justify-content:space-between; align-items:flex-start; margin-bottom:24px; }
.page-h1 { font-family:'DM Serif Display',serif; font-weight:400; font-size:28px; letter-spacing:-.4px; margin-bottom:4px; }
.page-sub { font-size:14px; color:var(--text-secondary); }

.toolbar { display: flex; align-items: center; gap: 12px; padding: 16px 20px; }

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

.badge-pending { background: rgba(245,158,11,0.14); color: #b45309; }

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

.action-btn {
  width: 30px; height: 30px; border-radius: 6px;
  border: 1px solid var(--border);
  background: transparent; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  font-size: 14px; transition: var(--transition);
}
.action-btn.view:hover { background: rgba(23,160,94,0.1); border-color: rgba(23,160,94,0.4); }

.imp-hint { font-size: 12.5px; color: var(--text-secondary); line-height: 1.9; margin-bottom: 12px; }
.imp-code {
  font-family: ui-monospace, monospace; font-size: 12px;
  background: var(--cream-2); border: 1px solid var(--border);
  border-radius: 6px; padding: 2px 8px;
}
.imp-textarea {
  width: 100%; height: 180px; resize: vertical;
  font-family: ui-monospace, monospace; font-size: 12.5px; line-height: 1.8;
}
.imp-textarea.dragover { border-color: var(--terra); background: var(--terra-soft); }
.imp-foot { display: flex; align-items: center; gap: 12px; margin-top: 10px; }
.imp-count { font-size: 13px; color: var(--text-secondary); flex: 1; }
.imp-count strong { color: var(--terra); }

.imp-svc { position: relative; margin-top: 14px; }
.imp-svc-label { display: block; font-size: 12.5px; color: var(--text-secondary); margin-bottom: 6px; }
.svc-trigger { display: flex; align-items: center; justify-content: space-between; gap: 8px; width: 100%; cursor: pointer; text-align: left; }
.imp-svc.open .svc-trigger { border-color: var(--terra); box-shadow: 0 0 0 3px var(--terra-soft); }
.svc-trigger-label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.svc-trigger-label.placeholder { color: var(--ink-4); }
.svc-arrow { width: 13px; height: 13px; flex-shrink: 0; color: var(--ink-4); transition: transform .2s var(--ease); }
.imp-svc.open .svc-arrow { transform: rotate(180deg); color: var(--terra); }
.svc-menu {
  position: absolute; bottom: calc(100% + 6px); left: 0; right: 0; z-index: 210;
  list-style: none; margin: 0; padding: 5px; max-height: 220px; overflow-y: auto;
  background: white; border: 1px solid var(--border);
  border-radius: var(--r); box-shadow: var(--sh3);
}
.svc-option {
  display: flex; align-items: center; gap: 10px;
  padding: 8px 10px; border-radius: var(--r-s);
  font-size: 13px; color: var(--ink-2); cursor: pointer;
  transition: var(--t);
}
.svc-option:hover { background: var(--cream-2); color: var(--ink); }
.svc-logo {
  width: 22px; height: 22px; border-radius: 6px; flex-shrink: 0;
  border: 1px solid var(--border); background: white;
  display: inline-flex; align-items: center; justify-content: center; overflow: hidden;
  font-size: 11px; font-weight: 700; color: var(--terra);
}
.svc-logo img { width: 15px; height: 15px; object-fit: contain; }
.svc-name { font-weight: 500; }
.svc-empty { padding: 14px 10px; text-align: center; font-size: 12.5px; color: var(--ink-4); }
.svc-pop-enter-active, .svc-pop-leave-active { transition: opacity .16s var(--ease), transform .16s var(--ease); }
.svc-pop-enter-from, .svc-pop-leave-to { opacity: 0; transform: translateY(6px); }

/* 取件弹窗（样式对齐用户端收件箱 Mail.vue） */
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
}
.mail-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 18px 24px; border-bottom: 1px solid var(--border); flex-shrink: 0; gap: 16px;
}
.mail-title { display: flex; align-items: center; gap: 10px; font-size: 15.5px; font-weight: 700; color: var(--ink); font-family: ui-monospace, monospace; }
.mail-sub { font-size: 12.5px; color: var(--ink-4); margin-top: 4px; }
.mail-head-actions { display: flex; align-items: center; gap: 12px; }
.mail-close { font-size: 13px; padding: 8px 18px; }

.search-wrap { position: relative; display: flex; align-items: center; }
.sender-wrap { width: 220px; }
.sender-combobox { width: 220px; }
.search-ic { position: absolute; left: 12px; top: 50%; transform: translateY(-50%); width: 15px; height: 15px; color: var(--ink-4); pointer-events: none; }
.s-input {
  width: 100%; padding: 9px 12px 9px 34px;
  border: 1px solid var(--border-2); border-radius: var(--r-s);
  font-size: 13px; color: var(--ink); outline: none; font-family: inherit;
  transition: var(--t); background: white;
}
.s-input:focus { border-color: var(--terra); box-shadow: 0 0 0 3px var(--terra-soft); }

.mail-body { flex: 1; display: grid; grid-template-columns: 280px 1fr; min-height: 0; }
.mail-list { border-right: 1px solid var(--border); overflow-y: auto; background: var(--cream); }
.mail-item { padding: 14px 18px; border-bottom: 1px solid var(--border); cursor: pointer; transition: var(--t); }
.mail-item:hover { background: var(--cream-2); }
.mail-item.active { background: white; border-left: 3px solid var(--terra); padding-left: 15px; }
.mi-from { font-size: 12px; font-weight: 700; color: var(--terra); margin-bottom: 3px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mi-subject { font-size: 13px; font-weight: 600; color: var(--ink); line-height: 1.4; margin-bottom: 4px; }
.mi-time { font-size: 11.5px; color: var(--ink-4); font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }

.mail-foot { padding: 14px; text-align: center; font-size: 12px; color: var(--ink-4); }

.mail-detail { overflow-y: auto; display: flex; flex-direction: column; }
.md-meta { padding: 20px 26px; border-bottom: 1px solid var(--border); }
.md-subject { font-size: 17px; font-weight: 800; color: var(--ink); margin-bottom: 8px; }
.md-from { font-size: 13px; color: var(--ink-3); margin-bottom: 3px; }
.md-time { font-size: 12px; color: var(--ink-4); font-family: var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.md-body { padding: 24px 26px; font-size: 14px; color: var(--ink-2); line-height: 1.9; word-break: break-word; }
.md-body :deep(img) { max-width: 100%; height: auto; }
.md-body :deep(a) { color: var(--terra); }
.md-text { white-space: pre-wrap; }
.mail-empty { padding: 40px 20px; text-align: center; font-size: 13px; color: var(--ink-4); }

@media (max-width: 900px) {
  .mail-body { grid-template-columns: 1fr; }
  .mail-detail { display: none; }
  .sender-wrap { width: 150px; }
  .sender-combobox { width: 150px; }
}

.action-btn.delete:hover { background: rgba(239,68,68,0.1); border-color: rgba(239,68,68,0.4); }

.btn-danger {
  background: rgba(239,68,68,0.15);
  color: var(--red); border: 1px solid rgba(239,68,68,0.3);
}
.btn-danger:hover { background: rgba(239,68,68,0.25); }
.box-svc-list { display: flex; flex-direction: column; gap: 10px; max-height: 320px; overflow-y: auto; }
.box-svc-item {
  display: flex; align-items: center; gap: 12px; padding: 12px 14px;
  border: 1px solid var(--border); border-radius: 12px; background: var(--cream-2, #fafafa);
  transition: var(--transition);
}
.box-svc-item:hover { border-color: var(--terra); background: white; }
.box-svc-logo {
  width: 36px; height: 36px; border-radius: 10px; background: white; flex-shrink: 0;
  border: 1px solid var(--border);
  display: flex; align-items: center; justify-content: center; overflow: hidden;
  font-weight: 700; font-size: 15px; color: var(--terra);
}
.box-svc-logo img { width: 22px; height: 22px; object-fit: contain; }
.box-svc-name { font-weight: 600; font-size: 14px; }
.box-svc-tag {
  margin-left: auto; font-size: 11px; font-weight: 700; padding: 3px 10px; border-radius: 999px;
  background: var(--sage-soft, rgba(23,160,94,.12)); color: var(--sage, #17a05e);
}
.svc-icon { display: inline-flex; align-items: center; justify-content: center; width: 28px; height: 28px; border-radius: 8px; background: var(--bg-soft, rgba(0,0,0,.04)); }
</style>
