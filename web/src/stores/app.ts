import { defineStore } from 'pinia'
import { api } from '@/lib/api'
import type { PublicSettings } from '@/types'
import { setLocale, type Locale } from '@/i18n'
import {
  type CodeTheme,
  CODE_THEME_IDS,
  loadCodeThemeStyles,
} from '@/lib/codeThemes'

export type ThemeMode = 'light' | 'dark' | 'system'
export type ThemeStyle = 'terminal' | 'classic' | 'ocean' | 'tokyo-night'

export type { CodeTheme }

function resolveTheme(mode: ThemeMode): 'light' | 'dark' {
  if (mode === 'system') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return mode
}

function applyTheme(mode: ThemeMode, style: ThemeStyle, codeTheme: CodeTheme) {
  const root = document.documentElement
  const resolved = resolveTheme(mode)
  root.setAttribute('data-theme-style', style)
  root.setAttribute('data-theme', resolved)
  root.setAttribute('data-code-theme', codeTheme)
  void loadCodeThemeStyles(codeTheme, resolved)
}

export const useAppStore = defineStore('app', {
  state: () => ({
    siteName: 'Keido',
    siteTagline: '',
    themeMode: (localStorage.getItem('keido-theme-mode') as ThemeMode) ||
      (localStorage.getItem('keido-theme') as ThemeMode) ||
      'dark',
    themeStyle: (localStorage.getItem('keido-theme-style') as ThemeStyle) || 'terminal',
    codeTheme: (localStorage.getItem('keido-code-theme') as CodeTheme) || 'tokyo-night',
    locale: (localStorage.getItem('keido-locale') as Locale) || 'zh',
    settingsLoaded: false,
  }),

  actions: {
    initTheme() {
      applyTheme(this.themeMode, this.themeStyle, this.codeTheme)
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (this.themeMode === 'system') {
          applyTheme('system', this.themeStyle, this.codeTheme)
        }
      })
    },

    setThemeMode(mode: ThemeMode) {
      this.themeMode = mode
      localStorage.setItem('keido-theme-mode', mode)
      localStorage.setItem('keido-theme', mode)
      applyTheme(mode, this.themeStyle, this.codeTheme)
      this.persistUserSettings()
    },

    setThemeStyle(style: ThemeStyle) {
      this.themeStyle = style
      localStorage.setItem('keido-theme-style', style)
      applyTheme(this.themeMode, style, this.codeTheme)
      this.persistUserSettings()
    },

    setCodeTheme(theme: CodeTheme) {
      this.codeTheme = theme
      localStorage.setItem('keido-code-theme', theme)
      applyTheme(this.themeMode, this.themeStyle, theme)
      this.persistUserSettings()
    },

    setLocale(locale: Locale, persist = true) {
      this.locale = locale
      localStorage.setItem('keido-locale', locale)
      setLocale(locale)
      if (persist) {
        this.persistUserSettings()
      }
    },

    async loadUserSettings() {
      try {
        const data = await api.get<Record<string, string>>('/me/settings')
        if (data.theme_mode && ['light', 'dark', 'system'].includes(data.theme_mode)) {
          this.themeMode = data.theme_mode as ThemeMode
          localStorage.setItem('keido-theme-mode', data.theme_mode)
          localStorage.setItem('keido-theme', data.theme_mode)
        }
        if (data.theme_style && ['terminal', 'classic', 'ocean', 'tokyo-night'].includes(data.theme_style)) {
          this.themeStyle = data.theme_style as ThemeStyle
          localStorage.setItem('keido-theme-style', data.theme_style)
        }
        if (data.code_theme && CODE_THEME_IDS.includes(data.code_theme as CodeTheme)) {
          this.codeTheme = data.code_theme as CodeTheme
          localStorage.setItem('keido-code-theme', data.code_theme)
        }
        if (data.locale && ['en', 'zh'].includes(data.locale)) {
          this.setLocale(data.locale as Locale, false)
        }
        applyTheme(this.themeMode, this.themeStyle, this.codeTheme)
        this.settingsLoaded = true
      } catch {
        /* guest or offline */
      }
    },

    async persistUserSettings() {
      try {
        await api.put('/me/settings', {
          theme_mode: this.themeMode,
          theme_style: this.themeStyle,
          code_theme: this.codeTheme,
          locale: this.locale,
        })
      } catch {
        /* ignore when not logged in */
      }
    },

    async fetchPublicSettings() {
      try {
        const data = await api.get<PublicSettings>('/settings/public')
        if (data.site_name) this.siteName = data.site_name
        if (data.site_tagline) this.siteTagline = data.site_tagline
      } catch {
        /* use defaults */
      } finally {
        this.settingsLoaded = true
      }
    },
  },
})
