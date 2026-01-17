import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'
import en from 'element-plus/dist/locale/en.mjs'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import router from './router'
import App from './App.vue'
import i18n from './plugins/i18n'
import { getLang, setLang } from './utils/i18n'
import './styles/tailwind.css'

const app = createApp(App)
const pinia = createPinia()

// 注册所有图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

app.use(pinia)
app.use(router)
app.use(i18n)

const currentLang = getLang()
let elLocale = currentLang === 'zh-CN' ? zhCn : en
app.use(ElementPlus, { locale: elLocale })

  // 预加载当前语言包（避免首次为空）
  ; (async () => {
    const lang = getLang()
    const mod = await import(`./locales/${lang}/index.ts`)
    i18n.global.setLocaleMessage(lang, mod.default)
  })()

app.mount('#app')