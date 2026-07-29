<template>
  <div class="layout">
    <nav class="navbar" :class="{scrolled}">
      <div class="nav-inner">
        <router-link to="/" class="nav-logo">
          <span class="logo-mark">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none">
              <path d="M3.5 8.5v7.2a3.3 3.3 0 0 0 3.3 3.3h10.4a3.3 3.3 0 0 0 3.3-3.3V8.5" stroke="white" stroke-width="1.9" stroke-linecap="round"/>
              <path d="M3.5 8.5 12 3.6l8.5 4.9-8.5 5.2-8.5-5.2Z" stroke="white" stroke-width="1.9" stroke-linejoin="round"/>
              <path d="M9.2 15.7v3.3M14.8 15.7v3.3" stroke="white" stroke-width="1.9" stroke-linecap="round" opacity=".85"/>
            </svg>
          </span>
          <span class="logo-word">Var<em>Y</em>Mail</span>
        </router-link>

        <ul class="nav-links">
          <li><router-link to="/">首页</router-link></li>
          <li><router-link to="/mail">购买邮箱</router-link></li>
          <li><router-link to="/api-docs">API 文档</router-link></li>
        </ul>

        <div class="nav-actions">
          <button v-if="!auth.isLoggedIn" class="btn btn-primary" @click="openLogin()">免费开始 <ArrowForwardOutline class="btn-ic" /></button>
          <button v-if="auth.isLoggedIn && noticeAvailable" class="notice-btn" :class="{ unread: noticeUnread }" title="公告" @click="openNotice">
            <MegaphoneOutline class="notice-ic" />
          </button>
          <div v-if="auth.isLoggedIn" class="user-menu" :class="{ open: userMenuOpen }" ref="userMenuRef">
            <button class="user-trigger" @click="userMenuOpen = !userMenuOpen">
              <span class="user-avatar">{{ auth.user.name.slice(0, 2).toUpperCase() }}</span>
              <span class="user-name">{{ auth.user.name }}</span>
              <ChevronDownOutline class="user-arrow" />
            </button>
            <Transition name="um-pop">
              <div class="user-dropdown" v-if="userMenuOpen">
                <router-link v-if="site.config.payEnabled" class="um-item" to="/recharge" @click="userMenuOpen = false">
                  <WalletOutline class="um-ic" /> 在线充值
                </router-link>
                <router-link v-if="site.config.payEnabled" class="um-item" to="/orders" @click="userMenuOpen = false">
                  <ReceiptOutline class="um-ic" /> 订单管理
                </router-link>
                <router-link class="um-item" to="/settings" @click="userMenuOpen = false">
                  <SettingsOutline class="um-ic" /> 用户设置
                </router-link>
                <router-link v-if="auth.isAdmin" class="um-item" to="/dashboard" @click="userMenuOpen = false">
                  <SpeedometerOutline class="um-ic" /> 后台管理
                </router-link>
                <div class="um-divider"></div>
                <button class="um-item danger" @click="doLogout">
                  <LogOutOutline class="um-ic" /> 退出登录
                </button>
              </div>
            </Transition>
          </div>
        </div>
      </div>
    </nav>

    <main class="layout-main">
      <slot />
    </main>

    <footer class="footer">
      <div class="footer-inner">
        <div class="f-grid">
          <div class="f-brand">
            <div class="f-logo">
              <span class="logo-mark logo-sm on-dark">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none">
                  <path d="M3.5 8.5v7.2a3.3 3.3 0 0 0 3.3 3.3h10.4a3.3 3.3 0 0 0 3.3-3.3V8.5" stroke="white" stroke-width="1.9" stroke-linecap="round"/>
                  <path d="M3.5 8.5 12 3.6l8.5 4.9-8.5 5.2-8.5-5.2Z" stroke="white" stroke-width="1.9" stroke-linejoin="round"/>
                  <path d="M9.2 15.7v3.3M14.8 15.7v3.3" stroke="white" stroke-width="1.9" stroke-linecap="round" opacity=".85"/>
                </svg>
              </span>
              <span class="logo-word on-dark-word">Var<em>Y</em>Mail</span>
            </div>
            <p class="f-desc">{{ site.config.siteDesc || '按服务取件的共享邮箱平台——只买你要的那份，花更少的钱办同样的事。' }}</p>
            <div class="f-social">
              <a class="fs-item" v-if="site.config.qqLink" :href="site.config.qqLink" target="_blank" rel="noopener" title="客服 QQ">
                <Qq class="fs-ic" />
              </a>
              <a class="fs-item" v-if="site.config.qqGroup" :href="site.config.qqGroup" target="_blank" rel="noopener" title="QQ 群">
                <PeopleOutline class="fs-ic" />
              </a>
              <a class="fs-item" v-if="site.config.supportEmail" :href="'mailto:' + site.config.supportEmail" title="邮箱">
                <MailOutline class="fs-ic" />
              </a>
              <a class="fs-item" v-if="site.config.shopUrl" :href="site.config.shopUrl" target="_blank" rel="noopener" title="小铺">
                <StorefrontOutline class="fs-ic" />
              </a>
            </div>
          </div>

          <div class="f-col">
            <div class="f-col-h">产品</div>
            <router-link to="/mail" class="f-link">购买邮箱</router-link>
            <router-link v-if="auth.isLoggedIn && auth.isAdmin" to="/dashboard" class="f-link">后台管理</router-link>
          </div>

          <div class="f-col">
            <div class="f-col-h">开发者</div>
            <router-link to="/api-docs" class="f-link">API 文档</router-link>
            <router-link to="/#how" class="f-link">使用流程</router-link>
            <router-link to="/#services" class="f-link">热门服务</router-link>
          </div>
        </div>

        <div class="f-bottom">
          <span>© 2025 VarYMail · 保留所有权利</span>
          <span class="f-slogan">只为需要的部分付钱</span>
        </div>
      </div>
    </footer>

    <Teleport to="body">
      <div class="modal-overlay" v-if="showNotice" @click.self="showNotice = false">
        <div class="modal notice-modal">
          <div class="lm-head">
            <h3 class="lm-title">📢 公告</h3>
            <button class="modal-close" @click="showNotice = false"><CloseOutline /></button>
          </div>
          <div class="notice-body">{{ notice.content }}</div>
          <button class="btn btn-primary lm-submit" style="margin-top:18px" @click="showNotice = false">我知道了</button>
        </div>
      </div>
    </Teleport>

    <Teleport to="body">
      <div class="modal-overlay" v-if="showLogin" @click.self="showLogin = false">
        <div class="modal login-modal">
          <div class="lm-head">
            <h3 class="lm-title">{{ modeTitle }}</h3>
            <button class="modal-close" @click="showLogin = false"><CloseOutline /></button>
          </div>
          <form class="lm-form" @submit.prevent="submitAuth">
            <template v-if="authMode === 'register'">
              <label class="lm-label">用户名</label>
              <input class="input" type="text" v-model="loginName" placeholder="6-18 位字母或数字（不可重复）" required minlength="6" maxlength="18" pattern="[A-Za-z0-9]+" />
            </template>
            <label class="lm-label">{{ authMode === 'register' ? '邮箱' : '用户名或邮箱' }}</label>
            <div class="lm-code-row">
              <input class="input lm-code-input" :type="authMode === 'register' ? 'email' : 'text'" v-model="loginEmail" :placeholder="authMode === 'register' ? 'you@example.com' : '用户名或邮箱'" required :disabled="emailLocked" :class="{ 'lm-locked': emailLocked }" />
              <button v-if="emailLocked" class="btn btn-ghost lm-code-btn" type="button" @click="emailLocked = false">修改</button>
            </div>
            <template v-if="needCode">
              <label class="lm-label">邮箱验证码</label>
              <div class="lm-code-row">
                <input class="input lm-code-input" type="text" v-model="loginCode" placeholder="6 位数字" required pattern="\d{6}" maxlength="6" />
                <button class="btn btn-ghost lm-code-btn" type="button" :disabled="codeCountdown > 0 || codeSending" @click="sendCode">
                  {{ codeSending ? '发送中…' : (codeCountdown > 0 ? codeCountdown + 's' : '获取验证码') }}
                </button>
              </div>
            </template>
            <label class="lm-label">{{ authMode === 'reset' ? '新密码' : '密码' }}</label>
            <input class="input" type="password" v-model="loginPass" :placeholder="authMode === 'login' ? '请输入密码' : '8-18 位，含大小写、数字、特殊符号'" required :minlength="authMode === 'login' ? 1 : 8" maxlength="18" />
            <button class="btn btn-primary lm-submit" type="submit" :disabled="authLoading">
              {{ authLoading ? '请稍候…' : modeSubmitText }}
            </button>
          </form>
          <template v-if="authMode === 'login'">
            <p class="lm-note">
              <template v-if="site.config.openRegister">还没有账号？<a class="lm-link" @click.prevent="switchMode('register')">免费注册</a></template>
              <template v-if="site.config.allowReset"><span v-if="site.config.openRegister"> · </span><a class="lm-link" @click.prevent="switchMode('reset')">忘记密码</a></template>
            </p>
          </template>
          <p class="lm-note" v-else>已有账号？<a class="lm-link" @click.prevent="switchMode('login')">直接登录</a></p>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useSiteStore } from '@/stores/site'
import { authApi } from '@/api/auth'
import message from '@/utils/message'
import { noticeApi } from '@/api/notice'
import { ChevronDownOutline, SettingsOutline, SpeedometerOutline, WalletOutline, ReceiptOutline, LogOutOutline, PeopleOutline, MailOutline, StorefrontOutline, ArrowForwardOutline, CloseOutline, MegaphoneOutline } from '@vicons/ionicons5'
import { Qq } from '@vicons/fa'

/* 站点信息来自后台「系统设置 → 站点信息」，启动时从 /api/site-config 拉取 */
const site = useSiteStore()

const scrolled = ref(false)
const h = () => { scrolled.value = window.scrollY > 20 }
onMounted(() => window.addEventListener('scroll', h))
onUnmounted(() => window.removeEventListener('scroll', h))

const showLogin = ref(false)
const authMode = ref('login') // login | register | reset
const loginName = ref('')
const loginEmail = ref('')
const loginPass = ref('')
const loginCode = ref('')
const authLoading = ref(false)
const codeSending = ref(false)
const codeCountdown = ref(0)
const emailLocked = ref(false)
let codeTimer = null

const modeTitle = computed(() => ({
  login: `登录 ${site.config.siteName}`,
  register: `注册 ${site.config.siteName}`,
  reset: '找回密码',
}[authMode.value]))

const modeSubmitText = computed(() => ({ login: '登录', register: '注册', reset: '重置密码' }[authMode.value]))

/* 注册是否要验证码看后台开关；找回密码必须验证码 */
const needCode = computed(() =>
  authMode.value === 'reset' || (authMode.value === 'register' && site.config.emailCodeRequired)
)

/* 密码规则与后端一致：只允许字母、数字与 ()`!@#$%^&*_-+=|{}[]:;'<>,.?，且大小写、数字、特殊符号各至少一个 */
const PASS_RE = /^(?=.*[A-Z])(?=.*[a-z])(?=.*\d)(?=.*[()`!@#$%^&*_\-+=|{}\[\]:;'<>,.?])[A-Za-z0-9()`!@#$%^&*_\-+=|{}\[\]:;'<>,.?]{8,18}$/
const PASS_RULE_MSG = "密码 8-18 位，只能用字母、数字和 ()`!@#$%^&*_-+=|{}[]:;'<>,.?，且需包含大写、小写、数字、特殊符号各一个"

function switchMode(mode) {
  authMode.value = mode
  // 切换 tab 时清空所有输入框
  loginName.value = ''
  loginEmail.value = ''
  loginPass.value = ''
  loginCode.value = ''
  emailLocked.value = false
}

async function sendCode() {
  if (!loginEmail.value) {
    message.warning(authMode.value === 'reset' ? '请先填写用户名或邮箱' : '请先填写邮箱')
    return
  }
  codeSending.value = true
  emailLocked.value = true
  try {
    const scene = authMode.value === 'reset' ? 'reset' : 'register'
    const res = await authApi.sendCode({ email: loginEmail.value, scene })
    // 开发模式（后端未配置 SMTP）直接回填验证码
    if (res.data?.dev_code) {
      loginCode.value = res.data.dev_code
      message.info('开发模式：验证码已自动填入')
    } else {
      message.success(scene === 'reset' ? '若该账号已注册，验证码已发送至绑定邮箱' : '验证码已发送，请查收邮件')
    }
    codeCountdown.value = 120
    codeTimer = setInterval(() => {
      if (--codeCountdown.value <= 0) clearInterval(codeTimer)
    }, 1000)
  } catch (e) {
    emailLocked.value = false
    message.error(e.response?.data?.message || '验证码发送失败')
  } finally {
    codeSending.value = false
  }
}

const auth = useAuthStore()
const router = useRouter()
/* 需登录页面被拦截时记下目标，登录/注册成功后跳转过去 */
const pendingRedirect = ref('')
const userMenuOpen = ref(false)
const userMenuRef = ref(null)

function openLogin(msg = '') {
  authMode.value = 'login'
  pendingRedirect.value = ''
  if (msg) message.warning(msg)
  showLogin.value = true
}

function afterAuthed() {
  if (pendingRedirect.value) {
    router.push(pendingRedirect.value)
    pendingRedirect.value = ''
  }
}

async function submitAuth() {
  authLoading.value = true
  try {
    if (authMode.value !== 'login' && !PASS_RE.test(loginPass.value)) {
      message.warning(PASS_RULE_MSG)
      return
    }
    if (authMode.value === 'register') {
      if (!/^[A-Za-z0-9]{6,18}$/.test(loginName.value.trim())) {
        message.warning('用户名 6-18 位，只能包含大小写字母和数字')
        return
      }
      await auth.register({ email: loginEmail.value, password: loginPass.value, name: loginName.value.trim(), code: loginCode.value })
      showLogin.value = false
      message.success('注册成功，欢迎加入！')
      fetchNotice(true)
      afterAuthed()
    } else if (authMode.value === 'reset') {
      await authApi.resetPassword({ account: loginEmail.value, password: loginPass.value, code: loginCode.value })
      switchMode('login')
      message.success('密码已重置，请用新密码登录')
    } else {
      await auth.login({ account: loginEmail.value, password: loginPass.value })
      showLogin.value = false
      message.success('登录成功')
      fetchNotice(true)
      afterAuthed()
    }
    loginPass.value = ''
    loginCode.value = ''
  } catch (e) {
    message.error(e.response?.data?.message || '请求失败，请稍后重试')
  } finally {
    authLoading.value = false
  }
}

async function doLogout() {
  userMenuOpen.value = false
  await auth.logout()
  message.success('已退出登录')
}

/* 登录过期 / 被挤下线：App.vue 统一判定后广播，这里弹登录框并带上提示 */
function onOpenLogin(e) {
  sessionStorage.removeItem('vm_relogin_msg') // 标记已消费，避免下次进首页误弹
  openLogin(e.detail || '登录已过期，请重新登录')
}

/* 路由守卫拦截需登录页面：弹登录框，登录成功后跳转过去 */
function onRequireLogin(e) {
  openLogin('请先登录')
  pendingRedirect.value = e.detail?.redirect || ''
}
onMounted(() => {
  window.addEventListener('vm-open-login', onOpenLogin)
  window.addEventListener('vm-require-login', onRequireLogin)
  // 后台布局被挤下线会跳回首页并留标记，这里读取后弹登录框
  const relogin = sessionStorage.getItem('vm_relogin_msg')
  if (relogin !== null) {
    sessionStorage.removeItem('vm_relogin_msg')
    openLogin(relogin || '登录已过期，请重新登录')
  }
  site.fetchConfig()
  auth.fetchMe()
})
onUnmounted(() => {
  window.removeEventListener('vm-open-login', onOpenLogin)
  window.removeEventListener('vm-require-login', onRequireLogin)
  if (codeTimer) clearInterval(codeTimer)
})

/* 公告：已读状态存后端（按公告内容哈希），公告更新全员重新未读；只要处于登录态就查一次，未读自动弹出 */
const showNotice = ref(false)
const notice = ref({ enabled: false, content: '', seen: true })

const noticeAvailable = computed(() => notice.value.enabled)
const noticeUnread = computed(() => notice.value.enabled && !notice.value.seen)

/* autoOpen 仅在登录/注册成功时为 true；刷新恢复会话只更新未读红点不自动弹 */
async function fetchNotice(autoOpen = false) {
  try {
    const res = await noticeApi.get()
    notice.value = res.data
    if (autoOpen && noticeUnread.value) openNotice()
  } catch { /* 忽略 */ }
}

function openNotice() {
  showNotice.value = true
  if (!notice.value.seen) {
    notice.value.seen = true
    noticeApi.markSeen().catch(() => {})
  }
}

watch(() => auth.isLoggedIn, (logged) => {
  if (logged) fetchNotice(false)
  else notice.value = { enabled: false, content: '', seen: true }
}, { immediate: true })

function onClickOutside(e) {
  if (userMenuRef.value && !userMenuRef.value.contains(e.target)) userMenuOpen.value = false
}
onMounted(() => document.addEventListener('click', onClickOutside))
onUnmounted(() => document.removeEventListener('click', onClickOutside))
</script>

<style scoped>
.layout { display: flex; flex-direction: column; min-height: 100vh; }
.layout-main { flex: 1; min-height: 100vh; background: white; }
.footer { margin-top: auto; }

.logo-mark {
  position: relative; width: 36px; height: 36px; border-radius: 11px;
  background: linear-gradient(135deg, #5f7cf0 0%, #2b50e0 55%, #1e3cc0 100%);
  display: flex; align-items: center; justify-content: center; flex-shrink: 0;
  box-shadow: 0 6px 18px rgba(43,80,224,.35), inset 0 1px 0 rgba(255,255,255,.35);
}
.logo-mark.logo-sm { width: 30px; height: 30px; border-radius: 9px; }
.logo-word {
  font-family: 'DM Serif Display', serif; font-size: 21px;
  color: var(--ink); letter-spacing: -.3px;
}
.logo-word em { font-style: italic; color: var(--terra); }
.logo-word.on-dark-word { color: white; font-size: 18px; }
.logo-word.on-dark-word em { color: var(--terra-light); }

/* 公告按钮 */
.notice-btn {
  position: relative; width: 38px; height: 38px; border-radius: 11px;
  border: 1px solid var(--border); background: white; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  color: var(--ink-2); transition: var(--t);
}
.notice-btn:hover { background: var(--cream-2); color: var(--terra); }
.notice-btn .notice-ic { width: 18px; height: 18px; }
.notice-btn.unread::after {
  content: ''; position: absolute; top: 7px; right: 7px; width: 8px; height: 8px;
  border-radius: 50%; background: #d64538; border: 2px solid white;
}

/* 公告弹窗 */
.notice-modal { max-width: 440px; }
.notice-body {
  white-space: pre-wrap; word-break: break-word;
  font-size: 14px; line-height: 1.7; color: var(--ink-2);
  max-height: 50vh; overflow-y: auto;
}

.f-grid {
  display: grid; grid-template-columns: 1.6fr 1fr 1fr;
  gap: 48px; padding: 12px 0 36px;
}
.f-brand { max-width: 340px; }
.f-logo { display: flex; align-items: center; gap: 10px; }
.f-desc { margin-top: 14px; font-size: 13px; line-height: 1.8; color: rgba(255,255,255,.55); }
.f-social { display: flex; align-items: center; gap: 10px; margin-top: 16px; }
.fs-item {
  width: 34px; height: 34px; border-radius: 10px;
  display: inline-flex; align-items: center; justify-content: center;
  background: rgba(255,255,255,.07); border: 1px solid rgba(255,255,255,.1);
  color: rgba(255,255,255,.6); transition: var(--t); text-decoration: none;
}
.fs-item:hover { background: var(--terra); border-color: var(--terra); color: white; }
.fs-ic { width: 16px; height: 16px; }

.f-col { display: flex; flex-direction: column; gap: 10px; }
.f-col-h { font-size: 12px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; color: rgba(255,255,255,.4); margin-bottom: 4px; }
.f-link { font-size: 13.5px; color: rgba(255,255,255,.72); text-decoration: none; transition: color .2s; width: fit-content; }
.f-link:hover { color: var(--terra-light); }
.f-bottom {
  display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px;
  padding-top: 20px; border-top: 1px solid rgba(255,255,255,.1);
  font-size: 12.5px; color: rgba(255,255,255,.4);
}
.f-slogan { font-style: italic; color: rgba(255,255,255,.3); }

@media (max-width: 720px) {
  .f-grid { grid-template-columns: 1fr; gap: 28px; }
  .f-bottom { justify-content: center; text-align: center; }
}

/* 登录后用户菜单 */
.user-menu { position: relative; }
.user-trigger {
  display: flex; align-items: center; gap: 8px;
  padding: 6px 12px 6px 6px; border-radius: 999px;
  background: white; border: 1.5px solid var(--border-2);
  cursor: pointer; transition: var(--t); font-family: 'DM Sans', sans-serif;
}
.user-trigger:hover, .user-menu.open .user-trigger { border-color: var(--terra); background: var(--terra-soft); }
.user-avatar {
  width: 26px; height: 26px; border-radius: 50%;
  background: linear-gradient(135deg, var(--terra), var(--terra-light)); color: white;
  display: flex; align-items: center; justify-content: center;
  font-size: 10px; font-weight: 800;
}
.user-name { font-size: 13.5px; font-weight: 600; color: var(--ink); max-width: 120px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.user-arrow { width: 12px; height: 12px; color: var(--ink-4); transition: transform .2s var(--ease); }
.user-menu.open .user-arrow { transform: rotate(180deg); color: var(--terra); }

.user-dropdown {
  position: absolute; top: calc(100% + 8px); right: 0; z-index: 300;
  min-width: 160px; padding: 5px;
  background: white; border: 1px solid var(--border);
  border-radius: var(--r); box-shadow: var(--sh3);
}
.um-item {
  display: flex; align-items: center; gap: 9px; width: 100%;
  padding: 9px 11px; border: none; background: none; border-radius: var(--r-s);
  font-size: 13px; font-weight: 500; color: var(--ink-2); cursor: pointer;
  transition: var(--t); font-family: 'DM Sans', sans-serif; text-align: left;
  text-decoration: none; box-sizing: border-box;
}
.um-item:hover { background: var(--cream-2); color: var(--ink); }
.um-item.danger { color: #d64545; }
.um-item.danger:hover { background: rgba(214,69,69,.08); }
.um-ic { width: 15px; height: 15px; }
.um-divider { height: 1px; background: var(--border); margin: 4px 6px; }

.um-pop-enter-active, .um-pop-leave-active { transition: opacity .16s var(--ease), transform .16s var(--ease); }
.um-pop-enter-from, .um-pop-leave-to { opacity: 0; transform: translateY(-6px); }

.login-modal { width: 400px; }
.lm-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
.lm-title { font-size: 18px; font-weight: 800; color: var(--ink); }
.lm-form { display: flex; flex-direction: column; gap: 8px; }
.lm-label { font-size: 12.5px; font-weight: 600; color: var(--ink-3); margin-top: 6px; }
.lm-submit { justify-content: center; margin-top: 14px; }
.lm-code-row { display: flex; gap: 8px; }
.lm-code-input { flex: 1; min-width: 0; }
.lm-code-btn { flex-shrink: 0; white-space: nowrap; min-width: 96px; justify-content: center; }
.lm-code-btn:disabled { opacity: .55; cursor: not-allowed; }
.lm-locked { opacity: .65; cursor: not-allowed; pointer-events: none; }
.lm-note { font-size: 12.5px; color: var(--ink-4); text-align: center; margin-top: 14px; }
.lm-link { color: var(--terra); cursor: pointer; font-weight: 600; }
</style>


