<template>
  <div>
    <div class="page-header-row">
      <div>
        <h1 class="page-h1">系统设置</h1>
        <p class="page-sub">站点与运营相关配置</p>
      </div>
      <button class="btn btn-primary save-btn" :disabled="saving" @click="save">{{ saving ? '保存中…' : (saved ? '已保存' : '保存设置') }}<CheckmarkOutline v-if="saved" class="btn-ic" /></button>
    </div>

    <div class="settings-grid">
      <!-- 站点信息 -->
      <div class="card set-card">
        <div class="set-head">
          <div class="set-icon" style="background:linear-gradient(135deg,#5f7cf0,#2b50e0)"><GlobeOutline /></div>
          <div>
            <h3 class="set-title">站点信息</h3>
            <p class="set-desc">对外展示的基础信息</p>
          </div>
        </div>
        <div class="form-group">
          <label class="form-label">站点名称</label>
          <input class="input" v-model="form.siteName" />
        </div>
        <div class="form-group">
          <label class="form-label">站点 URL</label>
          <input class="input" v-model="form.siteUrl" placeholder="https://example.com（支付回调等使用）" />
        </div>
        <div class="form-group">
          <label class="form-label">站点简介</label>
          <textarea class="input" v-model="form.siteDesc" rows="3"></textarea>
        </div>
        <div class="form-group">
          <label class="form-label">客服邮箱</label>
          <input class="input" v-model="form.supportEmail" type="email" />
        </div>
        <div class="form-group">
          <label class="form-label">站点 Logo</label>
          <div class="logo-row">
            <button type="button" class="logo-upload" :class="{ filled: form.siteLogo }" @click="$refs.logoInput.click()">
              <img v-if="form.siteLogo" :src="form.siteLogo" alt="logo" />
              <template v-else>
                <ImageOutline style="width:20px;height:20px" />
                <span>点击上传</span>
              </template>
              <span class="logo-mask" v-if="form.siteLogo">更换</span>
            </button>
            <div class="logo-side">
              <p class="field-hint" style="margin:0">支持 PNG / JPG，建议正方形，留空用默认。</p>
              <button v-if="form.siteLogo" type="button" class="logo-remove" @click="form.siteLogo = ''">移除</button>
            </div>
            <input ref="logoInput" type="file" accept=".png,.jpg,.jpeg" style="display:none" @change="onLogoPick" />
          </div>
        </div>
        <div class="field-grid">
          <div class="form-group">
            <label class="form-label">客服QQ链接</label>
            <input class="input" v-model="form.qqLink" placeholder="https://wpa.qq.com/…" />
          </div>
          <div class="form-group">
            <label class="form-label">QQ 群链接</label>
            <input class="input" v-model="form.qqGroup" placeholder="https://qm.qq.com/…" />
          </div>
        </div>
        <div class="form-group">
          <label class="form-label">商店链接</label>
          <input class="input" v-model="form.shopUrl" placeholder="https://…" />
        </div>
        <div class="form-group">
          <label class="form-label">其他平台单价 (元)</label>
          <p class="field-hint">首页价格对比区展示的市场价。</p>
          <input class="input" type="number" v-model.number="form.priceOther" min="0.01" step="0.01" placeholder="0.06"
            @input="form.priceOther = moneyInput($event)" />
        </div>
        <div class="form-group">
          <label class="form-label">VarYMail 单价 (元)</label>
          <p class="field-hint">首页价格对比区展示的本站价，立省百分比自动计算。</p>
          <input class="input" type="number" v-model.number="form.priceOurs" min="0.01" step="0.01" placeholder="0.02"
            @input="form.priceOurs = moneyInput($event)" />
        </div>
      </div>

      <!-- 公告配置 -->
      <div class="card set-card">
        <div class="set-head">
          <div class="set-icon" style="background:linear-gradient(135deg,#f7c04a,#e8a417)"><MegaphoneOutline /></div>
          <div>
            <h3 class="set-title">公告配置</h3>
            <p class="set-desc">前台顶部公告栏</p>
          </div>
        </div>
        <div class="form-group" style="margin-top:12px">
          <label class="form-label">公告内容</label>
          <textarea class="input" v-model="form.noticeContent" rows="3" placeholder="支持 Markdown 格式，留空不显示"></textarea>
        </div>
      </div>

      <!-- 充值 (易支付) -->
      <div class="card set-card">
        <div class="set-head">
          <div class="set-icon" style="background:linear-gradient(135deg,#3ecf8e,#17a05e)"><WalletOutline /></div>
          <div>
            <h3 class="set-title">充值 (易支付)</h3>
            <p class="set-desc">对接易支付。关闭后用户看不到充值入口。商户ID、密钥、支付地址不能为空。</p>
          </div>
        </div>
        <div class="switch-row">
          <div class="sr-text">
            <span class="sr-label">开启充值</span>
            <span class="sr-hint">关闭后前台不显示充值入口，且无法下单。</span>
          </div>
          <label class="switch"><input type="checkbox" v-model="form.payEnabled"><span class="track"></span></label>
        </div>
        <div class="form-group" style="margin-top:12px">
          <label class="form-label">支付地址</label>
          <p class="field-hint">易支付 API 根地址，自动拼 /mapi。</p>
          <input class="input" v-model="form.payApiUrl" placeholder="https://api.kpay.cc/epay" />
        </div>
        <div class="form-group">
          <label class="form-label">商户ID (PID)</label>
          <input class="input" v-model="form.payPid" placeholder="如 148" />
        </div>
        <div class="form-group">
          <label class="form-label">商户密钥</label>
          <input class="input" v-model="form.payKey" type="password" placeholder="•••" />
        </div>
        <div class="form-group">
          <label class="form-label">支付方式</label>
          <p class="field-hint">勾选哪些，前台就只显示哪些。</p>
          <div class="pay-grid">
            <button
              type="button"
              class="pay-item"
              v-for="c in payOptions"
              :key="c.key"
              :class="{ active: form[c.key] }"
              @click="form[c.key] = !form[c.key]"
            >
              <span class="pay-ic"><img :src="c.icon" width="20" height="20" alt="" /></span>
              <span class="pay-name">{{ c.label }}</span>
            </button>
          </div>
        </div>
        <div class="form-group">
          <label class="form-label">最低充值金额 (元)</label>
          <input class="input" type="number" v-model.number="form.payMinAmount" min="0.01" step="0.01" placeholder="0.01"
            @input="form.payMinAmount = moneyInput($event)" />
        </div>
      </div>

      <!-- 注册与登录 -->
      <div class="card set-card">
        <div class="set-head">
          <div class="set-icon" style="background:linear-gradient(135deg,#b58af9,#8b5cf6)"><PersonAddOutline /></div>
          <div>
            <h3 class="set-title">注册与登录</h3>
            <p class="set-desc">账号注册、找回与域名限制</p>
          </div>
        </div>
        <div class="switch-row">
          <div class="sr-text">
            <span class="sr-label">开放注册</span>
            <span class="sr-hint">关闭后只能由管理员手动创建账号（首个账号不受限）。</span>
          </div>
          <label class="switch"><input type="checkbox" v-model="form.openRegister"><span class="track"></span></label>
        </div>
        <div class="switch-row">
          <div class="sr-text">
            <span class="sr-label">注册/找回需要邮箱验证码</span>
            <span class="sr-hint">启用后注册、找回密码需输入邮件发送的验证码。</span>
          </div>
          <label class="switch"><input type="checkbox" v-model="form.emailCodeRequired"><span class="track"></span></label>
        </div>
        <div class="switch-row">
          <div class="sr-text">
            <span class="sr-label">支持找回密码</span>
            <span class="sr-hint">{{ form.emailCodeRequired ? '凭邮箱+邮件验证码重置。' : '需先开启「注册/找回需要邮箱验证码」。' }}</span>
          </div>
          <label class="switch"><input type="checkbox" v-model="form.allowReset" :disabled="!form.emailCodeRequired"><span class="track"></span></label>
        </div>
        <div class="form-group" style="margin-top:14px">
          <label class="form-label">允许的邮箱后缀</label>
          <div class="tag-box">
            <span class="tag-chip" v-for="(t, i) in form.allowedSuffixes" :key="t">
              {{ t }}<button class="tag-x" @click="removeSuffix(i)"><CloseOutline /></button>
            </span>
            <input
              class="tag-input"
              v-model="newSuffix"
              placeholder="留空 = 不限制，输入后缀回车添加"
              @keydown.enter.prevent="addSuffix"
            />
          </div>
          <p class="field-hint" style="margin-top:8px">输入后缀按回车添加（如 gmail.com），点 × 删除。留空 = 不限制，允许任意域名注册。</p>
        </div>
      </div>

      <!-- 邮件服务 (SMTP) -->
      <div class="card set-card">
        <div class="set-head">
          <div class="set-icon" style="background:linear-gradient(135deg,#5ec8f2,#0e93d3)"><MailOutline /></div>
          <div>
            <h3 class="set-title">邮件服务 (SMTP)</h3>
            <p class="set-desc">发送注册 / 找回密码的验证码邮件</p>
          </div>
        </div>
        <p class="field-hint" style="margin-bottom:14px">465 端口自动用 SSL，其余端口可选 STARTTLS。</p>
        <div class="form-group">
          <label class="form-label">SMTP 主机</label>
          <input class="input" v-model="form.smtpHost" placeholder="smtp.resend.com" />
        </div>
        <div class="field-grid">
          <div class="form-group">
            <label class="form-label">端口</label>
            <input class="input" type="number" v-model.number="form.smtpPort" min="1" max="65535" placeholder="465" />
          </div>
          <div class="form-group">
            <label class="form-label">用户名</label>
            <input class="input" v-model="form.smtpUser" placeholder="resend" />
          </div>
        </div>
        <div class="form-group">
          <label class="form-label">密码 / 授权码</label>
          <input class="input" v-model="form.smtpPass" type="password" placeholder="•••" />
        </div>
        <div class="form-group">
          <label class="form-label">发件地址 (From)</label>
          <input class="input" v-model="form.smtpFrom" type="email" placeholder="noreply@varymail.io" />
        </div>
        <div class="switch-row">
          <div class="sr-text">
            <span class="sr-label">使用 STARTTLS</span>
            <span class="sr-hint">端口 587 等明文端口加密会话；465 端口已自动用 SSL，无需开启。</span>
          </div>
          <label class="switch"><input type="checkbox" v-model="form.smtpStarttls"><span class="track"></span></label>
        </div>

        <div class="test-send">
          <label class="form-label">测试发送（用已保存的配置发一封测试邮件验证）</label>
          <div class="test-row">
            <input class="input" v-model="testEmail" type="email" placeholder="收件邮箱，如 you@example.com" style="flex:1" />
            <button class="btn btn-primary" :disabled="testing" @click="sendTest">
              {{ testing ? '发送中…' : (testSent ? '已发送' : '发送测试') }}<CheckmarkOutline v-if="!testing && testSent" class="btn-ic" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { GlobeOutline, PersonAddOutline, MailOutline, MegaphoneOutline, WalletOutline, ImageOutline, CheckmarkOutline, CloseOutline } from '@vicons/ionicons5'
import wechatIcon from '@/assets/wechat.svg'
import alipayIcon from '@/assets/alipay.svg'
import { settingApi } from '@/api/setting'
import { uploadApi } from '@/api/upload'
import message from '@/utils/message'
import { trimMoney, moneyInput } from '@/utils/money'

const form = reactive({
  siteName: 'VarYMail',
  siteUrl: '',
  siteDesc: '',
  supportEmail: '',
  siteLogo: '',
  qqLink: '',
  qqGroup: '',
  shopUrl: '',
  noticeEnabled: false,
  noticeContent: '',
  noticeClosable: true,
  payEnabled: false,
  payApiUrl: '',
  payPid: '',
  payKey: '',
  payWechat: true,
  payAlipay: true,
  payMinAmount: 0.01,
  priceOther: 0.06,
  priceOurs: 0.02,
  openRegister: true,
  emailCodeRequired: true,
  allowReset: true,
  allowedSuffixes: [],
  smtpHost: '',
  smtpPort: '',
  smtpUser: '',
  smtpPass: '',
  smtpFrom: '',
  smtpStarttls: false,
})

onMounted(async () => {
  try {
    const res = await settingApi.getSettings()
    Object.assign(form, res.data)
    origLogo.value = form.siteLogo || ''
    if (!form.smtpPort) form.smtpPort = ''
  } catch (e) {
    message.error(e.response?.data?.message || '加载配置失败')
  }
})

// 支付方式多选（图标卡片，样式同前台充值页）
const payOptions = [
  { key: 'payWechat', label: '微信支付', icon: wechatIcon },
  { key: 'payAlipay', label: '支付宝', icon: alipayIcon },
]

// 找回密码依赖邮箱验证码：关闭验证码时强制关闭找回密码
watch(() => form.emailCodeRequired, (v) => {
  if (!v) form.allowReset = false
})

const newSuffix = ref('')
function addSuffix() {
  const v = newSuffix.value.trim().replace(/^@/, '')
  if (v && !form.allowedSuffixes.includes(v)) form.allowedSuffixes.push(v)
  newSuffix.value = ''
}
function removeSuffix(i) { form.allowedSuffixes.splice(i, 1) }

/* 选图只本地预览，保存时才上传；logoFile 为待上传文件，origLogo 为服务器上的旧图 */
const logoFile = ref(null)
const origLogo = ref('')

function onLogoPick(e) {
  const file = e.target.files?.[0]
  e.target.value = ''
  if (!file) return
  if (!/\.(png|jpe?g)$/i.test(file.name)) return message.error('仅支持 PNG / JPG 图片')
  if (form.siteLogo?.startsWith('blob:')) URL.revokeObjectURL(form.siteLogo)
  logoFile.value = file
  form.siteLogo = URL.createObjectURL(file)
}

const testEmail = ref('')
const testing = ref(false)
const testSent = ref(false)
async function sendTest() {
  if (!testEmail.value || testing.value) return
  testing.value = true
  try {
    await settingApi.testMail({ email: testEmail.value })
    testSent.value = true
    message.success('测试邮件已发送，请查收')
    setTimeout(() => { testSent.value = false }, 1500)
  } catch (e) {
    message.error(e.response?.data?.message || '发送失败')
  } finally {
    testing.value = false
  }
}

const saved = ref(false)
const saving = ref(false)
async function save() {
  if (saving.value) return
  const payMinAmount = trimMoney(form.payMinAmount)
  if (!(payMinAmount >= 0.01)) {
    message.error('最低充值金额不可以小于 0.01')
    return
  }
  form.payMinAmount = payMinAmount
  const priceOther = trimMoney(form.priceOther)
  const priceOurs = trimMoney(form.priceOurs)
  if (!(priceOther >= 0.01) || !(priceOurs >= 0.01)) {
    message.error('价格不可以小于 0.01')
    return
  }
  form.priceOther = priceOther
  form.priceOurs = priceOurs
  saving.value = true
  try {
    if (logoFile.value) {
      const res = await uploadApi.image(logoFile.value, origLogo.value)
      if (form.siteLogo?.startsWith('blob:')) URL.revokeObjectURL(form.siteLogo)
      form.siteLogo = res.data.url
      origLogo.value = res.data.url
      logoFile.value = null
    }
    const smtpPort = Number(form.smtpPort) || 0
    // 公告：有内容即启用，留空即关闭
    form.noticeEnabled = !!form.noticeContent.trim()
    await settingApi.updateSettings({ ...form, smtpPort })
    saved.value = true
    message.success('设置已保存')
    setTimeout(() => { saved.value = false }, 1500)
  } catch (e) {
    message.error(e.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.page-header-row { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 26px; }
.page-h1 { font-family: 'DM Serif Display', serif; font-weight: 400; font-size: 28px; letter-spacing: -.4px; margin-bottom: 4px; }
.page-sub { font-size: 14px; color: var(--text-secondary); }
.save-btn { box-shadow: var(--sh-terra); }

/* 瀑布流布局：卡片高度不一也能紧凑排列，超宽屏自动三列 */
.settings-grid { column-count: 2; column-gap: 20px; }
@media (min-width: 1600px) { .settings-grid { column-count: 3; } }
@media (max-width: 1000px) { .settings-grid { column-count: 1; } }

.set-card {
  display: inline-block; width: 100%; margin: 0 0 20px;
  padding: 26px; border-radius: 20px; break-inside: avoid;
}
.set-card:hover { box-shadow: var(--sh2); }
.set-head { display: flex; align-items: center; gap: 14px; margin-bottom: 20px; }
.set-icon {
  width: 42px; height: 42px; border-radius: 13px; color: white; flex-shrink: 0;
  display: flex; align-items: center; justify-content: center;
  box-shadow: 0 6px 14px rgba(16,24,40,.14);
}
.set-icon svg { width: 20px; height: 20px; }
.set-title { font-size: 15.5px; font-weight: 700; }
.set-desc { font-size: 12px; color: var(--text-muted); margin-top: 2px; }

.field-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
textarea.input { resize: vertical; min-height: 72px; line-height: 1.6; }

/* ── custom switch ── */
.switch-row {
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
  padding: 9px 0; cursor: pointer;
}
.sr-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.sr-label { font-size: 13.5px; color: var(--ink); font-weight: 500; }
.sr-hint { font-size: 12px; color: var(--text-secondary); line-height: 1.5; }

.switch { position: relative; width: 40px; height: 22px; flex-shrink: 0; display: inline-block; cursor: pointer; }
.switch input { position: absolute; opacity: 0; width: 0; height: 0; }
.switch .track {
  position: absolute; inset: 0; border-radius: 999px;
  background: var(--cream-4); transition: background .2s var(--ease);
}
.switch .track::after {
  content: ''; position: absolute; top: 3px; left: 3px; width: 16px; height: 16px;
  background: white; border-radius: 50%;
  box-shadow: 0 1px 3px rgba(16,24,40,.3);
  transition: transform .2s var(--ease);
}
.switch input:checked + .track { background: var(--terra); }
.switch input:checked + .track::after { transform: translateX(18px); }
.switch input:disabled + .track { opacity: .45; cursor: not-allowed; }
.switch-row:hover .track { filter: brightness(.97); }

/* ── tag input ── */
.tag-box {
  display: flex; flex-wrap: wrap; align-items: center; gap: 8px;
  padding: 8px 10px; background: white;
  border: 1px solid var(--border-2); border-radius: var(--r-s);
  transition: var(--t); cursor: text;
}
.tag-box:focus-within { border-color: var(--terra); box-shadow: 0 0 0 3px var(--terra-soft); }
.tag-chip {
  display: inline-flex; align-items: center; gap: 5px;
  background: var(--terra-soft); color: var(--terra);
  font-size: 12px; font-weight: 600; padding: 4px 6px 4px 10px; border-radius: 999px;
}
.tag-x {
  border: none; background: rgba(43,80,224,.14); color: var(--terra);
  width: 16px; height: 16px; border-radius: 50%; cursor: pointer;
  font-size: 11px; line-height: 1; display: flex; align-items: center; justify-content: center;
  transition: var(--t);
}
.tag-x:hover { background: var(--terra); color: white; }
.tag-x svg { width: 10px; height: 10px; }
.tag-input {
  flex: 1; min-width: 180px; border: none; outline: none;
  font-size: 13px; font-family: 'DM Sans', sans-serif; color: var(--ink);
  padding: 4px 2px; background: transparent;
}
.tag-input::placeholder { color: var(--ink-4); }

.field-hint { font-size: 12px; color: var(--text-secondary); margin: -2px 0 8px; line-height: 1.5; }

/* SMTP test */
.test-send { margin-top: 16px; padding-top: 16px; border-top: 1px dashed var(--border); }
.test-row { display: flex; gap: 10px; align-items: center; }

/* logo upload */
.logo-row { display: flex; align-items: center; gap: 14px; }
.logo-upload {
  position: relative; width: 72px; height: 72px; border-radius: 14px; flex-shrink: 0; overflow: hidden;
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
.logo-side { display: flex; flex-direction: column; gap: 8px; align-items: flex-start; }
.logo-remove {
  border: none; background: var(--cream-2); color: var(--ink-3);
  font-size: 12px; font-weight: 600; padding: 5px 12px; border-radius: 999px;
  cursor: pointer; transition: var(--t); font-family: 'DM Sans', sans-serif;
}
.logo-remove:hover { background: rgba(214,69,69,.12); color: var(--red); }

/* 支付方式多选（图标卡片，同前台充值页） */
.pay-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; max-width: 420px; }
.pay-item {
  position: relative; display: flex; align-items: center; justify-content: center; gap: 10px;
  padding: 14px; border: 1.5px solid var(--border); border-radius: var(--r-l);
  background: white; cursor: pointer; transition: var(--t);
  font-size: 14px; font-weight: 600; color: var(--ink); font-family: 'DM Sans', sans-serif;
}
.pay-ic {
  width: 32px; height: 32px; border-radius: 9px;
  background: var(--cream-2); border: 1px solid var(--border);
  display: flex; align-items: center; justify-content: center; transition: var(--t);
}
.pay-item:hover { border-color: rgba(43,80,224,.45); transform: translateY(-1px); box-shadow: var(--sh1); }
.pay-item.active {
  border-color: var(--terra);
  background: color-mix(in srgb, var(--terra) 6%, white);
  font-weight: 700;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--terra) 13%, transparent);
}
.pay-item.active .pay-ic { background: white; border-color: rgba(43,80,224,.25); }
.pay-item.active::after {
  content: ''; position: absolute; top: -7px; right: -7px; width: 19px; height: 19px;
  border-radius: 50%; background: var(--terra);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='white' stroke-width='4.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M5 13l4 4 10-10'/%3E%3C/svg%3E");
  background-size: 10px 10px; background-position: center; background-repeat: no-repeat;
  box-shadow: 0 2px 6px rgba(43,80,224,.4);
}
</style>

