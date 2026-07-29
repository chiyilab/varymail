<template>
  <div>
    <div class="page-header-row">
      <div>
        <h1 class="page-h1">服务管理</h1>
        <p class="page-sub">共 {{ total }} 个服务</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">
        <span>＋</span> 新建服务
      </button>
    </div>

    <div class="toolbar card">
      <div class="search-bar" style="flex:1;max-width:360px">
        <span class="search-icon"><SearchOutline style="width:15px;height:15px" /></span>
        <input class="input" placeholder="搜索服务名称..." v-model="keyword" />
      </div>
      <UiSelect style="width:140px" v-model="stockFilter" :options="[
        { label: '全部库存', value: '' },
        { label: '充足', value: 'ok' },
        { label: '少量', value: 'low' },
        { label: '不足', value: 'out' },
      ]" />
      <UiSelect style="width:140px" v-model="statusFilter" :options="[
        { label: '全部状态', value: '' },
        { label: '上架', value: 'active' },
        { label: '下架', value: 'inactive' },
      ]" />
    </div>

    <div class="data-table" style="margin-top:20px">
      <div class="table-wrap" v-if="services.length">
        <table>
          <thead>
            <tr>
              <th>服务</th>
              <th>库存</th>
              <th>可用邮箱</th>
              <th>创建时间</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in paged" :key="s.id">
              <td>
                <div class="flex items-center gap-3">
                  <span class="svc-icon"><img :src="s.logo" width="18" height="18" alt=""></span>
                  <span style="font-weight:600;font-size:14px">{{ s.name }}</span>
                </div>
              </td>
              <td>
                <span class="stock-badge" :class="s.stock">{{ stockText(s.stock) }}</span>
              </td>
              <td style="font-size:13px;font-weight:600;color:var(--terra);font-variant-numeric:tabular-nums">{{ s.available ?? 0 }}</td>
              <td class="time-cell" style="color:var(--text-muted);font-size:13px">{{ s.created_at }}</td>
              <td>
                <span class="badge" :class="'badge-'+s.status">{{ s.status === 'active' ? '上架' : '下架' }}</span>
              </td>
              <td>
                <div style="display:flex;gap:6px">
                  <button class="action-btn edit" @click="openEdit(s)" title="编辑">
                    <CreateOutline style="width:14px;height:14px;color:var(--terra)" />
                  </button>
                  <button class="action-btn delete" @click="confirmDelete(s)" title="删除">
                    <TrashOutline style="width:14px;height:14px;color:var(--red)" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="empty-state" v-else>
        <p style="font-size:15px;font-weight:500">暂无服务数据</p>
        <p style="font-size:13px;color:var(--text-muted);margin-top:6px">点击右上角「新建服务」添加</p>
      </div>

      <div class="pagination" v-if="total">
        <UiPagination v-model:page="page" :total="total" :page-size="pageSize" />
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <div class="modal-overlay" v-if="showModal" @click.self="closeModal">
      <div class="modal">
        <div class="modal-header">
          <span class="modal-title">{{ isEdit ? '编辑服务' : '新建服务' }}</span>
          <button class="modal-close" @click="closeModal"><CloseOutline /></button>
        </div>
        <form @submit.prevent="submitForm">
          <div class="form-group">
            <label class="form-label">服务名称 *</label>
            <input class="input" v-model="form.name" placeholder="如 Netflix" required/>
          </div>
          <div class="form-group">
            <label class="form-label">Logo *</label>
            <div class="logo-row">
              <button type="button" class="logo-upload" :class="{ filled: form.logo }" @click="$refs.logoInput.click()">
                <img v-if="form.logo" :src="form.logo" alt="logo" />
                <template v-else>
                  <ImageOutline style="width:18px;height:18px" />
                  <span>点击上传</span>
                </template>
                <span class="logo-mask" v-if="form.logo">更换</span>
              </button>
              <p class="field-hint" style="margin:0">支持 PNG / JPG，建议正方形。</p>
              <input ref="logoInput" type="file" accept=".png,.jpg,.jpeg" style="display:none" @change="onLogoPick" />
            </div>
          </div>
          <div class="form-group">
            <label class="form-label">接收邮箱配置 *</label>
            <input class="input" v-model="form.sender_email" placeholder="如 message@adobe.com，用于分辨该服务的邮件" required/>
          </div>
          <div class="form-group">
            <label class="form-label">正则匹配规则 *</label>
            <input class="input" v-model="form.code_regex" placeholder="如 \d{6}，用于提取邮件中的验证码" style="font-family:ui-monospace,monospace" required/>
          </div>
          <div class="form-group">
            <label class="form-label">状态 *</label>
            <UiSelect v-model="form.status" :options="[
              { label: '上架', value: 'active' },
              { label: '下架', value: 'inactive' },
            ]" />
          </div>
          <div class="form-actions">
            <button type="button" class="btn btn-secondary" @click="closeModal">取消</button>
            <button type="submit" class="btn btn-primary">{{ isEdit ? '保存修改' : '创建服务' }}</button>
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
          确定要删除服务 <strong style="color:var(--text-primary)">{{ deleteTarget?.name }}</strong> 吗？
          此操作不可撤销。
        </p>
        <div class="form-actions">
          <button class="btn btn-secondary" @click="showDelete=false">取消</button>
          <button class="btn btn-danger" @click="doDelete">确认删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { SearchOutline, CreateOutline, TrashOutline, CloseOutline, ImageOutline } from '@vicons/ionicons5'
import UiSelect from '@/components/UiSelect.vue'
import UiPagination from '@/components/UiPagination.vue'
import { serviceApi } from '@/api/service'
import { uploadApi } from '@/api/upload'
import message from '@/utils/message'

const keyword = ref('')
const stockFilter = ref('')
const statusFilter = ref('')

// 过滤与分页全部走后端接口：返回 {items, total}
const services = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
async function loadServices() {
  try {
    const res = await serviceApi.list({
      keyword: keyword.value.trim(),
      stock: stockFilter.value,
      status: statusFilter.value,
      page: page.value,
      pageSize,
    })
    services.value = res.data?.items || []
    total.value = res.data?.total || 0
  } catch (e) {
    message.error(e.response?.data?.message || '加载失败')
  }
}
onMounted(loadServices)

const paged = computed(() => services.value)

let kwTimer = null
watch(keyword, () => {
  clearTimeout(kwTimer)
  kwTimer = setTimeout(() => { page.value = 1; loadServices() }, 300)
})
watch([stockFilter, statusFilter], () => { page.value = 1; loadServices() })
watch(page, loadServices)

function stockText(v) { return v === 'ok' ? '充足' : v === 'low' ? '少量' : '不足' }

const showModal = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const form = ref({ name: '', logo: '', sender_email: '', code_regex: '', status: 'active' })
/* 选图只本地预览，提交时才上传；logoFile 为待上传文件，origLogo 为服务器上的旧图 */
const logoFile = ref(null)
const origLogo = ref('')

function resetLogoPreview() {
  if (form.value.logo?.startsWith('blob:')) URL.revokeObjectURL(form.value.logo)
  logoFile.value = null
}

function openCreate() {
  resetLogoPreview()
  isEdit.value = false
  editId.value = null
  origLogo.value = ''
  form.value = { name: '', logo: '', sender_email: '', code_regex: '', status: 'active' }
  showModal.value = true
}
function openEdit(s) {
  resetLogoPreview()
  isEdit.value = true
  editId.value = s.id
  origLogo.value = s.logo || ''
  form.value = { name: s.name, logo: s.logo, sender_email: s.sender_email || '', code_regex: s.code_regex || '', status: s.status }
  showModal.value = true
}
function closeModal() { showModal.value = false }

function onLogoPick(e) {
  const file = e.target.files?.[0]
  e.target.value = ''
  if (!file) return
  if (!/\.(png|jpe?g)$/i.test(file.name)) return message.error('仅支持 PNG / JPG 图片')
  if (form.value.logo?.startsWith('blob:')) URL.revokeObjectURL(form.value.logo)
  logoFile.value = file
  form.value.logo = URL.createObjectURL(file)
}

async function submitForm() {
  if (!form.value.name.trim()) return message.error('服务名称必填')
  if (!form.value.logo) return message.error('Logo 必填')
  if (!form.value.sender_email.trim()) return message.error('接收邮箱配置必填')
  if (!form.value.code_regex.trim()) return message.error('正则匹配规则必填')
  if (!form.value.status) return message.error('状态必填')
  try {
    if (logoFile.value) {
      const res = await uploadApi.image(logoFile.value, origLogo.value)
      if (form.value.logo?.startsWith('blob:')) URL.revokeObjectURL(form.value.logo)
      form.value.logo = res.data.url
      logoFile.value = null
    }
    if (isEdit.value) {
      await serviceApi.update(editId.value, form.value)
      message.success('已保存')
    } else {
      await serviceApi.create(form.value)
      message.success('已创建')
    }
    closeModal()
    await loadServices()
  } catch (e) {
    message.error(e.response?.data?.message || '保存失败')
  }
}

const showDelete = ref(false)
const deleteTarget = ref(null)
function confirmDelete(s) {
  deleteTarget.value = s
  showDelete.value = true
}
async function doDelete() {
  try {
    await serviceApi.remove(deleteTarget.value.id)
    showDelete.value = false
    await loadServices()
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

.svc-icon {
  width: 32px; height: 32px; border-radius: 8px; background: var(--cream-2);
  display: flex; align-items: center; justify-content: center; flex-shrink: 0;
}

.stock-badge {
  font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 999px;
  background: var(--sage-soft); color: var(--sage);
}
.stock-badge.low { background: rgba(232,164,23,.14); color: #c98c10; }
.stock-badge.out { background: rgba(214,69,56,.12); color: #c2382a; }

.action-btn {
  width: 30px; height: 30px; border-radius: 6px;
  border: 1px solid var(--border);
  background: transparent; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  font-size: 14px; transition: var(--transition);
}
.action-btn.edit:hover { background: rgba(99,102,241,0.1); border-color: rgba(99,102,241,0.4); }
.action-btn.delete:hover { background: rgba(239,68,68,0.1); border-color: rgba(239,68,68,0.4); }

.btn-danger {
  background: rgba(239,68,68,0.15);
  color: var(--red); border: 1px solid rgba(239,68,68,0.3);
}
.btn-danger:hover { background: rgba(239,68,68,0.25); }

.logo-row { display: flex; align-items: center; gap: 14px; }
.field-hint { font-size: 12px; color: var(--text-secondary); line-height: 1.5; }
.logo-upload {
  position: relative; width: 64px; height: 64px; border-radius: 12px; flex-shrink: 0; overflow: hidden;
  border: 1.5px dashed var(--border-2); background: white; cursor: pointer;
  display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 4px;
  color: var(--ink-4); font-size: 11px; font-family: 'DM Sans', sans-serif; transition: var(--t);
}
.logo-upload:hover { border-color: var(--terra); color: var(--terra); }
.logo-upload.filled { border-style: solid; }
.logo-upload img { width: 100%; height: 100%; object-fit: contain; }
.logo-mask {
  position: absolute; inset: 0; display: flex; align-items: center; justify-content: center;
  background: rgba(16,24,40,.45); color: white; font-size: 12px; font-weight: 600;
  opacity: 0; transition: var(--t);
}
.logo-upload:hover .logo-mask { opacity: 1; }
</style>
