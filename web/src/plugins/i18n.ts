import { createI18n } from 'vue-i18n'

const normalize = (l: string) => (l || '').toLowerCase().startsWith('zh') ? 'zh-CN' : 'en-US'
const stored = typeof localStorage !== 'undefined' ? localStorage.getItem('lang') : null
const locale = stored ? stored : normalize(typeof navigator !== 'undefined' ? navigator.language : 'zh-CN')

export const messages: Record<string, any> = {
  'zh-CN': {},
  'en-US': {}
}

const i18n = createI18n({
  legacy: false,
  locale,
  fallbackLocale: 'zh-CN',
  messages,
  globalInjection: true
})

export default i18n


