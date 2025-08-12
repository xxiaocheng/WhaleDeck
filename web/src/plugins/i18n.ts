
import { createI18n } from 'vue-i18n'

// 规范化语言代码：将 zh / en 等统一映射为 zh-CN / en-US
const normalize = (langCode: string) =>
  (langCode || '').toLowerCase().startsWith('zh') ? 'zh-CN' : 'en-US'

// 读取本地缓存并规范化；兼容历史上写入的 'zh' / 'en'
const storedRaw = typeof localStorage !== 'undefined' ? localStorage.getItem('lang') : null
const stored = storedRaw ? normalize(storedRaw) : null
const locale = stored ?? normalize(typeof navigator !== 'undefined' ? navigator.language : 'zh-CN')

// 预载入两种语言，避免应用启动阶段出现找不到 key 的告警
import zhCN from '../locales/zh-CN/index.ts'
import enUS from '../locales/en-US/index.ts'

export const messages: Record<string, any> = {
  'zh-CN': zhCN,
  'en-US': enUS
}

const i18n = createI18n({
  legacy: false,
  locale,
  fallbackLocale: 'zh-CN',
  messages,
  globalInjection: true
})

// 将规范化后的值写回，清理历史值
try {
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('lang', locale)
  }
} catch {}

export default i18n
