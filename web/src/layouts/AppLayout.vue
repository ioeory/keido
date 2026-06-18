<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { Sun, Moon, Monitor, PenLine, Shield, User, LogIn, LogOut } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import Button from '@/components/ui/Button.vue'

const auth = useAuthStore()
const app = useAppStore()
const route = useRoute()

const themeIcon = computed(() => {
  if (app.theme === 'dark') return Moon
  if (app.theme === 'light') return Sun
  return Monitor
})

function cycleTheme() {
  const order = ['light', 'dark', 'system'] as const
  const idx = order.indexOf(app.theme as typeof order[number])
  app.setTheme(order[(idx + 1) % order.length])
}
</script>

<template>
  <div class="min-h-screen bg-background text-foreground">
    <header class="sticky top-0 z-40 border-b border-border bg-surface/95 backdrop-blur">
      <div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
        <RouterLink to="/" class="font-heading text-2xl font-semibold no-underline">
          {{ app.siteName }}
        </RouterLink>

        <nav class="hidden items-center gap-1 sm:flex" aria-label="Main">
          <RouterLink
            to="/"
            class="rounded-md px-3 py-2 text-sm no-underline hover:bg-background"
            :class="{ 'text-accent': route.path === '/' }"
          >
            Feed
          </RouterLink>
          <RouterLink
            to="/articles"
            class="rounded-md px-3 py-2 text-sm no-underline hover:bg-background"
            :class="{ 'text-accent': route.path === '/articles' }"
          >
            Articles
          </RouterLink>
          <RouterLink
            to="/memes"
            class="rounded-md px-3 py-2 text-sm no-underline hover:bg-background"
            :class="{ 'text-accent': route.path === '/memes' }"
          >
            Memes
          </RouterLink>
        </nav>

        <div class="flex items-center gap-1">
          <Button variant="ghost" size="sm" aria-label="Toggle theme" @click="cycleTheme">
            <component :is="themeIcon" class="h-4 w-4" />
          </Button>

          <template v-if="auth.isLoggedIn">
            <RouterLink v-if="auth.isAuthor" to="/studio" class="no-underline">
              <Button variant="ghost" size="sm">
                <PenLine class="h-4 w-4" />
                <span class="hidden sm:inline">Studio</span>
              </Button>
            </RouterLink>
            <RouterLink v-if="auth.isAdmin" to="/admin" class="no-underline">
              <Button variant="ghost" size="sm">
                <Shield class="h-4 w-4" />
                <span class="hidden sm:inline">Admin</span>
              </Button>
            </RouterLink>
            <RouterLink to="/account" class="no-underline">
              <Button variant="ghost" size="sm">
                <User class="h-4 w-4" />
                <span class="hidden sm:inline">Account</span>
              </Button>
            </RouterLink>
            <Button variant="ghost" size="sm" aria-label="Logout" @click="auth.logout()">
              <LogOut class="h-4 w-4" />
            </Button>
          </template>
          <template v-else>
            <RouterLink to="/login" class="no-underline">
              <Button variant="ghost" size="sm">
                <LogIn class="h-4 w-4" />
                Login
              </Button>
            </RouterLink>
          </template>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-5xl px-4 py-8">
      <p v-if="app.siteTagline" class="mb-6 text-center text-sm text-muted">{{ app.siteTagline }}</p>
      <RouterView />
    </main>
  </div>
</template>
