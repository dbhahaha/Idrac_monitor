import { createI18n } from 'vue-i18n'
import zhCN from './zh-CN'
import enUS from './en-US'

export type Locale = 'zh-CN' | 'en-US'

export const STORAGE_KEY = 'idrac_locale'

export function getStoredLocale(): Locale {
  const v = localStorage.getItem(STORAGE_KEY)
  if (v === 'en-US') return 'en-US'
  return 'zh-CN'
}

export const i18n = createI18n({
  legacy: false,
  locale: getStoredLocale(),
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS
  }
})

export function setLocale(loc: Locale) {
  i18n.global.locale.value = loc
  localStorage.setItem(STORAGE_KEY, loc)
}
