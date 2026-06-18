import { defineStore } from 'pinia'
import { api } from '@/lib/api'
import { useAppStore } from './app'
import type { User, UserRole } from '@/types'

async function navigate(path: string) {
  const { default: router } = await import('@/router')
  await router.push(path)
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as User | null,
    loading: true,
  }),

  getters: {
    isLoggedIn: (s) => !!s.user,
    role: (s): UserRole | null => s.user?.role ?? null,
    isAuthor: (s) => s.user?.role === 'author' || s.user?.role === 'admin',
    isAdmin: (s) => s.user?.role === 'admin',
  },

  actions: {
    async fetchMe() {
      try {
        const data = await api.get<{ user: User }>('/auth/me')
        this.user = data.user
      } catch {
        this.user = null
      } finally {
        this.loading = false
      }
    },

    async login(username: string, password: string) {
      const data = await api.post<{ user: User }>('/auth/login', { username, password })
      this.user = data.user
      await useAppStore().loadUserSettings()
      await navigate('/')
    },

    async register(
      username: string,
      password: string,
      display_name: string,
      invite_code?: string,
    ) {
      await api.post('/auth/register', {
        username,
        password,
        display_name,
        invite_code: invite_code || undefined,
      })
      await navigate('/login')
    },

    async logout() {
      await api.post('/auth/logout')
      this.user = null
      await navigate('/')
    },
  },
})
