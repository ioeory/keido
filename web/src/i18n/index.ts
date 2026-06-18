import { createI18n } from 'vue-i18n'
import en from '../locales/en.json'
import zh from '../locales/zh.json'

export type Locale = 'en' | 'zh'

const saved = (localStorage.getItem('keido-locale') as Locale) || 'zh'

export const i18n = createI18n({
  legacy: false,
  locale: saved,
  fallbackLocale: 'en',
  messages: { en, zh },
})

export function setLocale(locale: Locale) {
  i18n.global.locale.value = locale
  localStorage.setItem('keido-locale', locale)
  document.documentElement.lang = locale === 'zh' ? 'zh-CN' : 'en'
}

document.documentElement.lang = saved === 'zh' ? 'zh-CN' : 'en'
