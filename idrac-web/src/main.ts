import { createApp, watch } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import enUS from 'element-plus/es/locale/lang/en'
import 'element-plus/dist/index.css'

import App from './App.vue'
import router from './router'
import { i18n, getStoredLocale } from './locales'
import './styles/index.scss'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(i18n)

const elementLocaleMap: Record<string, any> = {
  'zh-CN': zhCn,
  'en-US': enUS
}
app.use(ElementPlus, { locale: elementLocaleMap[getStoredLocale()] })

watch(
  () => i18n.global.locale.value,
  (v) => {
    document.documentElement.lang = v
  },
  { immediate: true }
)

app.mount('#app')
