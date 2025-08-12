import i18n from '../plugins/i18n'

export const t = (k: string, v?: any) => i18n.global.t(k as any, v)

export async function setLang(lang: 'zh-CN' | 'en-US') {
  if ((i18n.global as any).locale.value === lang) return
  const mod = await import(`../locales/${lang}/index.ts`)
    ; (i18n.global as any).setLocaleMessage(lang, mod.default)
    ; (i18n.global as any).locale.value = lang
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('lang', lang)
  }
}

export const getLang = () => (i18n.global as any).locale.value as 'zh-CN' | 'en-US'


