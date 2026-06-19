import { defineStore } from 'pinia'
import { api } from '@/lib/api'
import type { PublicSettings } from '@/types'
import { setLocale, type Locale } from '@/i18n'
import {
  type CodeTheme,
  CODE_THEME_IDS,
  loadCodeThemeStyles,
} from '@/lib/codeThemes'
import {
  type CustomThemeConfig,
  type ThemeStyle,
  type PresetThemeStyle,
  PRESET_STYLES,
  applyCustomThemeOptions,
  applyCustomTokens,
  clearCustomTokens,
  parseCustomTheme,
  serializeCustomTheme,
  tokensForMode,
} from '@/lib/themeCustom'
import { clearFontOverrides } from '@/lib/themeFonts'
import {
  applyThemeBackground,
  clearThemeBackground,
  loadThemeBackgroundFromStorage,
  parseThemeBackground,
  saveThemeBackgroundToStorage,
  serializeThemeBackground,
  type ThemeBackgroundConfig,
} from '@/lib/themeBackground'

export type ThemeMode = 'light' | 'dark' | 'system'
export type { ThemeStyle, PresetThemeStyle }
export type { CodeTheme }

function resolveTheme(mode: ThemeMode): 'light' | 'dark' {
  if (mode === 'system') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return mode
}

function loadCustomFromStorage(): CustomThemeConfig | null {
  return parseCustomTheme(localStorage.getItem('keido-theme-custom'))
}

function applyTheme(
  mode: ThemeMode,
  style: ThemeStyle,
  codeTheme: CodeTheme,
  custom: CustomThemeConfig | null,
  background: ThemeBackgroundConfig | null,
) {
  const root = document.documentElement
  const resolved = resolveTheme(mode)
  const effectiveStyle = style === 'custom' && custom ? 'custom' : style === 'custom' ? 'terminal' : style

  root.setAttribute('data-theme-style', effectiveStyle)
  root.setAttribute('data-theme', resolved)
  root.setAttribute('data-code-theme', codeTheme)

  clearCustomTokens(root)
  clearFontOverrides(root)
  applyCustomThemeOptions(root, null)
  clearThemeBackground(root)

  if (style === 'custom' && custom) {
    applyCustomTokens(root, tokensForMode(custom, resolved))
    applyCustomThemeOptions(root, custom)
  }

  applyThemeBackground(root, background)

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
    themeCustom: loadCustomFromStorage(),
    themeBackground: loadThemeBackgroundFromStorage(),
    codeTheme: (localStorage.getItem('keido-code-theme') as CodeTheme) || 'tokyo-night',
    locale: (localStorage.getItem('keido-locale') as Locale) || 'zh',
    settingsLoaded: false,
  }),

  actions: {
    initTheme() {
      applyTheme(this.themeMode, this.themeStyle, this.codeTheme, this.themeCustom, this.themeBackground)
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (this.themeMode === 'system') {
          applyTheme('system', this.themeStyle, this.codeTheme, this.themeCustom, this.themeBackground)
        }
      })
    },

    setThemeMode(mode: ThemeMode) {
      this.themeMode = mode
      localStorage.setItem('keido-theme-mode', mode)
      localStorage.setItem('keido-theme', mode)
      applyTheme(mode, this.themeStyle, this.codeTheme, this.themeCustom, this.themeBackground)
      this.persistUserSettings()
    },

    setThemeStyle(style: ThemeStyle) {
      this.themeStyle = style
      localStorage.setItem('keido-theme-style', style)
      if (style !== 'custom') {
        this.themeCustom = null
        localStorage.removeItem('keido-theme-custom')
      }
      applyTheme(this.themeMode, style, this.codeTheme, this.themeCustom, this.themeBackground)
      this.persistUserSettings()
    },

    setThemeCustom(custom: CustomThemeConfig | null) {
      if (custom) {
        this.themeCustom = custom
        this.themeStyle = 'custom'
        localStorage.setItem('keido-theme-style', 'custom')
        localStorage.setItem('keido-theme-custom', serializeCustomTheme(custom))
      } else {
        this.themeCustom = null
        localStorage.removeItem('keido-theme-custom')
      }
      applyTheme(this.themeMode, this.themeStyle, this.codeTheme, this.themeCustom, this.themeBackground)
      this.persistUserSettings()
    },

    setThemeBackground(background: ThemeBackgroundConfig | null) {
      if (!background?.imageUrl?.trim()) {
        this.themeBackground = null
      } else {
        this.themeBackground = {
          enabled: background.enabled,
          imageUrl: background.imageUrl.trim(),
          overlayOpacity: background.overlayOpacity,
        }
      }
      saveThemeBackgroundToStorage(this.themeBackground)
      applyTheme(this.themeMode, this.themeStyle, this.codeTheme, this.themeCustom, this.themeBackground)
      this.persistUserSettings()
    },

    setCodeTheme(theme: CodeTheme) {
      this.codeTheme = theme
      localStorage.setItem('keido-code-theme', theme)
      applyTheme(this.themeMode, this.themeStyle, theme, this.themeCustom, this.themeBackground)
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
        if (data.theme_style === 'custom') {
          const custom = parseCustomTheme(data.theme_custom)
          if (custom) {
            this.themeStyle = 'custom'
            this.themeCustom = custom
            localStorage.setItem('keido-theme-style', 'custom')
            localStorage.setItem('keido-theme-custom', serializeCustomTheme(custom))
          }
        } else if (data.theme_style && PRESET_STYLES.includes(data.theme_style as PresetThemeStyle)) {
          this.themeStyle = data.theme_style as PresetThemeStyle
          this.themeCustom = null
          localStorage.setItem('keido-theme-style', data.theme_style)
          localStorage.removeItem('keido-theme-custom')
        }
        if (data.code_theme && CODE_THEME_IDS.includes(data.code_theme as CodeTheme)) {
          this.codeTheme = data.code_theme as CodeTheme
          localStorage.setItem('keido-code-theme', data.code_theme)
        }
        if (data.locale && ['en', 'zh'].includes(data.locale)) {
          this.setLocale(data.locale as Locale, false)
        }
        const bg = parseThemeBackground(data.theme_background)
        if ('theme_background' in data) {
          this.themeBackground = bg
          saveThemeBackgroundToStorage(bg)
        }
        applyTheme(this.themeMode, this.themeStyle, this.codeTheme, this.themeCustom, this.themeBackground)
        this.settingsLoaded = true
      } catch {
        /* guest or offline */
      }
    },

    async persistUserSettings() {
      try {
        const payload: Record<string, string> = {
          theme_mode: this.themeMode,
          theme_style: this.themeStyle,
          code_theme: this.codeTheme,
          locale: this.locale,
        }
        if (this.themeStyle === 'custom' && this.themeCustom) {
          payload.theme_custom = serializeCustomTheme(this.themeCustom)
        } else {
          payload.theme_custom = ''
        }
        payload.theme_background = serializeThemeBackground(this.themeBackground)
        await api.put('/me/settings', payload)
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
