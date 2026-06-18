import { defineStore } from 'pinia'
import { api } from '@/lib/api'
import type { PublicSettings } from '@/types'

type ThemeMode = 'light' | 'dark' | 'system'

function resolveTheme(mode: ThemeMode): 'light' | 'dark' {
  if (mode === 'system') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return mode
}

function applyTheme(mode: ThemeMode) {
  document.documentElement.setAttribute('data-theme', resolveTheme(mode))
}

export const useAppStore = defineStore('app', {
  state: () => ({
    siteName: 'Keido',
    siteTagline: '',
    theme: (localStorage.getItem('keido-theme') as ThemeMode) || 'system',
    settingsLoaded: false,
  }),

  actions: {
    initTheme() {
      applyTheme(this.theme)
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (this.theme === 'system') applyTheme('system')
      })
    },

    setTheme(mode: ThemeMode) {
      this.theme = mode
      localStorage.setItem('keido-theme', mode)
      applyTheme(mode)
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
