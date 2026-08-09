<template>
  <section class="page">
    <div class="page-inner">
      <div class="page-head">
        <h1 class="page-title">用户设置</h1>
        <p class="page-desc">管理你的账户信息、密码与 API Key。</p>
      </div>

      <div class="settings-layout">
        <!-- 账户信息 -->
        <div class="s-card card-w">
          <div class="s-card-head">
            <PersonOutline class="s-card-ic" />
            <span class="s-card-title">账户信息</span>
          </div>
          <div class="info-rows">
            <div class="info-row">
              <span class="info-label">用户名</span>
              <span class="info-val">{{ auth.user?.name || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">绑定邮箱</span>
              <span class="info-val">{{ auth.user?.email || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">角色</span>
              <span class="badge badge-admin" v-if="auth.isAdmin">管理员</span>
              <span class="badge badge-user" v-else>普通用户</span>
            </div>
            <div class="info-row">
              <span class="info-label">账户余额</span>
              <span class="info-val accent">¥{{ (auth.user?.recharged ?? 0).toFixed(2) }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">累计充值</span>
              <span class="info-val">¥{{ (auth.user?.total_recharged ?? 0).toFixed(2) }}</span>
            </div>
          </div>
        </div>

        <!-- 修改密码 -->
        <div class="s-card card-w">
          <div class="s-card-head">
            <LockClosedOutline class="s-card-ic" />
            <span class="s-card-title">修改密码</span>
          </div>
          <form class="s-form" @submit.prevent="changePassword">
            <div class="form-group">
              <label class="form-label">当前密码</label>
              <input class="input" type="password" v-model="pwd.old" placeholder="请输入当前密码" required />
            </div>
            <div class="form-group">
              <label class="form-label">新密码</label>
              <input class="input" type="password" v-model="pwd.new1" placeholder="8-18 位，含大小写、数字、特殊符号" minlength="8" maxlength="18" required />
            </div>
            <div class="form-group">
              <label class="form-label">确认新密码</label>
              <input class="input" type="password" v-model="pwd.new2" placeholder="再输入一次新密码" minlength="8" required />
            </div>
            <button class="btn btn-primary s-submit" type="submit" :disabled="pwdSaving">{{ pwdSaving ? '保存中…' : '保存新密码' }}</button>
          </form>
        </div>

        <!-- API Key 设置 -->
        <div class="s-card card-w">
          <div class="s-card-head">
            <KeyOutline class="s-card-ic" />
            <span class="s-card-title">API Key 设置</span>
          </div>
          <p class="s-hint">用于调用 VarYMail 开放 API，请妥善保管，不要泄露给他人。</p>
          <div class="key-box">
            <span class="key-text">{{ apiKey || '••••••••••••••••••' }}</span>
            <button v-if="apiKey" class="icon-btn" :title="keyCopied ? '已复制' : '复制'" @click="copyKey">
              <CheckmarkOutline v-if="keyCopied" class="icon-ic ok" />
              <CopyOutline v-else class="icon-ic" />
            </button>
          </div>
          <button class="btn btn-outline s-regen" @click="regenKey" :disabled="keyLoading">
            <RefreshOutline style="width:14px;height:14px" /> {{ keyLoading ? '请稍候…' : '重新生成 Key' }}
          </button>
          <p class="s-hint warn">重新生成后旧 Key 立即失效，正在使用它的程序需要更新。</p>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  PersonOutline, LockClosedOutline, KeyOutline,
  CopyOutline, CheckmarkOutline, RefreshOutline,
} from '@vicons/ionicons5'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/auth'
import message from '@/utils/message'

const auth = useAuthStore()
const router = useRouter()

/* 修改密码 */
const pwd = reactive({ old: '', new1: '', new2: '' })
const pwdSaving = ref(false)

/* 密码规则与后端一致：只允许字母、数字与 ()`!@#$%^&*_-+=|{}[]:;'<>,.?，且大小写、数字、特殊符号各至少一个 */
const PASS_RE = /^(?=.*[A-Z])(?=.*[a-z])(?=.*\d)(?=.*[()`!@#$%^&*_\-+=|{}\[\]:;'<>,.?])[A-Za-z0-9()`!@#$%^&*_\-+=|{}\[\]:;'<>,.?]{8,18}$/
const PASS_RULE_MSG = "密码 8-18 位，只能用字母、数字和 ()`!@#$%^&*_-+=|{}[]:;'<>,.?，且需包含大写、小写、数字、特殊符号各一个"

async function changePassword() {
  if (pwd.new1 !== pwd.new2) {
    message.error('两次输入的新密码不一致')
    return
  }
  if (!PASS_RE.test(pwd.new1)) {
    message.error(PASS_RULE_MSG)
    return
  }
  pwdSaving.value = true
  try {
    await authApi.changePassword({ old_password: pwd.old, new_password: pwd.new1 })
    pwd.old = pwd.new1 = pwd.new2 = ''
    // 改密后全部下线：回首页弹登录框重新登录
    router.push('/')
    window.dispatchEvent(new CustomEvent('vm-auth-expired', { detail: '密码已修改，请用新密码重新登录' }))
  } catch (e) {
    message.error(e.response?.data?.message || '保存失败，请稍后重试')
  } finally {
    pwdSaving.value = false
  }
}

/* API Key：平时只显示占位符，仅重新生成后临时显示新 Key 供复制 */
const apiKey = ref('')
const keyCopied = ref(false)
const keyLoading = ref(false)

async function copyKey() {
  if (!apiKey.value) return
  try {
    await navigator.clipboard.writeText(apiKey.value)
    keyCopied.value = true
    setTimeout(() => { keyCopied.value = false }, 1500)
  } catch (e) { /* clipboard unavailable */ }
}

async function regenKey() {
  keyLoading.value = true
  try {
    const res = await authApi.regenApiKey()
    apiKey.value = res.data.api_key
    message.success('新 Key 已生效，旧 Key 已失效，请及时复制保存')
  } catch (e) {
    message.error(e.response?.data?.message || '生成失败')
  } finally {
    keyLoading.value = false
  }
}

onMounted(() => {
  auth.fetchMe()
})
</script>

<style scoped>
.page { padding-top: calc(var(--nav-h) + 36px); padding-bottom: 96px; }
.page-inner { max-width: 1304px; margin: 0 auto; padding: 0 32px; }
.page-head { margin-bottom: 24px; }
.page-title { font-size: clamp(24px, 2.8vw, 30px); font-weight: 800; color: var(--ink); margin-bottom: 6px; }
.page-desc { font-size: 14px; color: var(--ink-3); }

.card-w { background: white; border: 1px solid var(--border); border-radius: var(--r-l); box-shadow: var(--sh1); }

.settings-layout { display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; align-items: start; }

.s-card { padding: 22px; }
.s-card-head { display: flex; align-items: center; gap: 9px; margin-bottom: 18px; }
.s-card-ic { width: 17px; height: 17px; color: var(--terra); }
.s-card-title { font-size: 15px; font-weight: 800; color: var(--ink); }

.info-rows { display: flex; flex-direction: column; }
.info-row {
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
  padding: 12px 0; border-bottom: 1px solid var(--border);
}
.info-row:last-child { border-bottom: none; }
.info-label { font-size: 13px; color: var(--ink-3); flex-shrink: 0; }
.info-val { font-size: 13.5px; font-weight: 600; color: var(--ink); text-align: right; word-break: break-all; }
.info-val.accent { color: var(--terra); font-weight: 800; }

.s-form { display: flex; flex-direction: column; }
.s-submit { justify-content: center; margin-top: 4px; }

.s-hint { font-size: 12.5px; color: var(--ink-3); line-height: 1.7; margin-bottom: 14px; }
.s-hint.warn { color: #c98c10; margin: 12px 0 0; }
.key-box {
  display: flex; align-items: center; gap: 6px;
  padding: 10px 12px; background: var(--cream-2);
  border: 1px solid var(--border); border-radius: var(--r-s);
  margin-bottom: 14px;
}
.key-text { flex: 1; font-size: 12.5px; font-family: ui-monospace, monospace; color: var(--ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.icon-btn {
  background: none; border: none; cursor: pointer; padding: 5px;
  display: inline-flex; border-radius: 6px; transition: var(--t); flex-shrink: 0;
}
.icon-btn:hover { background: var(--cream-3); }
.icon-ic { width: 14px; height: 14px; color: var(--ink-3); }
.icon-ic.ok { color: var(--sage); }
.s-regen { font-size: 13px; padding: 9px 16px; }

@media (max-width: 1000px) {
  .settings-layout { grid-template-columns: 1fr; }
}
</style>

