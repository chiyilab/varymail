import { createDiscreteApi } from 'naive-ui'

// 脱离组件上下文的全局 message（主题与 App.vue 的 themeOverrides 保持一致）
const { message } = createDiscreteApi(['message'], {
  configProviderProps: {
    themeOverrides: {
      common: {
        primaryColor: '#2b50e0',
        borderRadius: '8px',
        fontFamily: "'DM Sans', -apple-system, 'PingFang SC', 'Microsoft YaHei', sans-serif",
      },
    },
  },
})

export default message
