<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Sun, Moon, Monitor, PenLine, Shield, User, LogIn, LogOut, Menu, X } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import Button from '@/components/ui/Button.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'

const auth = useAuthStore()
const app = useAppStore()
const route = useRoute()
const { t } = useI18n()
const mobileOpen = ref(false)

const isFeedRoute = computed(() =>
  ['feed', 'articles', 'memes'].includes(String(route.name)),
)

const themeIcon = computed(() => {
  if (app.themeMode === 'dark') return Moon
  if (app.themeMode === 'light') return Sun
  return Monitor
})

const navItems = [
  { to: '/', labelKey: 'nav.feed', match: (p: string) => p === '/' },
  { to: '/articles', labelKey: 'nav.articles', match: (p: string) => p === '/articles' },
  { to: '/memes', labelKey: 'nav.memes', match: (p: string) => p === '/memes' },
]

function cycleTheme() {
  const order = ['light', 'dark', 'system'] as const
  const idx = order.indexOf(app.themeMode as typeof order[number])
  app.setThemeMode(order[(idx + 1) % order.length])
}

function navClass(active: boolean) {
  return ['nav-link', active ? 'nav-link-active' : 'text-foreground'].join(' ')
}

function closeMobile() {
  mobileOpen.value = false
}
</script>

<template>
  <div class="min-h-dvh bg-background text-foreground">
    <a href="#main-content" class="skip-link">{{ t('nav.skipToContent') }}</a>

    <header class="sticky top-0 z-40 border-b border-border bg-surface/95 backdrop-blur">
      <div class="mx-auto flex max-w-5xl items-center justify-between gap-2 px-4 py-3 sm:gap-4">
        <div class="flex min-w-0 items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            class="sm:hidden"
            :aria-label="mobileOpen ? t('nav.closeMenu') : t('nav.openMenu')"
            :aria-expanded="mobileOpen"
            @click="mobileOpen = !mobileOpen"
          >
            <X v-if="mobileOpen" class="h-5 w-5" />
            <Menu v-else class="h-5 w-5" />
          </Button>
          <RouterLink to="/" class="truncate font-heading text-xl font-semibold no-underline sm:text-2xl">
            {{ app.siteName }}
          </RouterLink>
        </div>

        <nav class="hidden items-center gap-0.5 sm:flex" aria-label="Main">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            :class="navClass(item.match(route.path))"
          >
            {{ t(item.labelKey) }}
          </RouterLink>
        </nav>

        <div class="flex shrink-0 items-center gap-1">
          <LanguageSwitcher />
          <Button variant="ghost" size="sm" :aria-label="t('nav.toggleTheme')" @click="cycleTheme">
            <component :is="themeIcon" class="h-4 w-4" />
          </Button>

          <template v-if="auth.isLoggedIn">
            <RouterLink v-if="auth.isAuthor" to="/studio" class="no-underline" @click="closeMobile">
              <Button variant="ghost" size="sm">
                <PenLine class="h-4 w-4" />
                <span class="hidden md:inline">{{ t('nav.studio') }}</span>
              </Button>
            </RouterLink>
            <RouterLink v-if="auth.isAdmin" to="/admin" class="no-underline" @click="closeMobile">
              <Button variant="ghost" size="sm">
                <Shield class="h-4 w-4" />
                <span class="hidden md:inline">{{ t('nav.admin') }}</span>
              </Button>
            </RouterLink>
            <RouterLink to="/account" class="no-underline" @click="closeMobile">
              <Button variant="ghost" size="sm">
                <User class="h-4 w-4" />
                <span class="hidden md:inline">{{ t('nav.account') }}</span>
              </Button>
            </RouterLink>
            <Button variant="ghost" size="sm" :aria-label="t('nav.logout')" @click="auth.logout()">
              <LogOut class="h-4 w-4" />
            </Button>
          </template>
          <template v-else>
            <RouterLink to="/login" class="no-underline" @click="closeMobile">
              <Button variant="ghost" size="sm">
                <LogIn class="h-4 w-4" />
                <span class="hidden sm:inline">{{ t('nav.login') }}</span>
              </Button>
            </RouterLink>
          </template>
        </div>
      </div>

      <nav
        v-if="mobileOpen"
        class="border-t border-border bg-surface px-4 py-3 sm:hidden"
        aria-label="Mobile"
      >
        <div class="flex flex-col gap-1">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            :class="navClass(item.match(route.path))"
            @click="closeMobile"
          >
            {{ t(item.labelKey) }}
          </RouterLink>
        </div>
      </nav>
    </header>

    <main id="main-content" class="mx-auto max-w-5xl px-4 py-8" tabindex="-1">
      <p v-if="app.siteTagline && !isFeedRoute" class="site-tagline mb-6 text-center text-sm text-muted">{{ app.siteTagline }}</p>
      <RouterView />
    </main>
  </div>
</template>
