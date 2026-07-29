import { defineStore } from 'pinia'
import { ref } from 'vue'
import { settingApi } from '@/api/setting'

// 公开站点配置（站点信息 / 注册开关 / 验证码开关等），前台启动时拉取
export const useSiteStore = defineStore('site', () => {
  const config = ref({
    siteName: 'VarYMail',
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
    priceOther: 0.06,
    priceOurs: 0.02,
    openRegister: true,
    emailCodeRequired: true,
    allowReset: true,
    allowedSuffixes: [],
  })
  const loaded = ref(false)

  async function fetchConfig() {
    try {
      const res = await settingApi.getSiteConfig()
      config.value = { ...config.value, ...res.data }
      loaded.value = true
    } catch (e) {
      console.error('Failed to fetch site config:', e)
    }
  }

  return { config, loaded, fetchConfig }
})
