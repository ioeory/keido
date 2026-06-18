<script setup lang="ts">
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  LayoutDashboard,
  Mail,
  MessageSquare,
  Users,
  Settings,
  ArrowLeft,
} from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'

const app = useAppStore()
const route = useRoute()
const { t } = useI18n()

const links = [
  { to: '/admin', labelKey: 'admin.dashboard', icon: LayoutDashboard, exact: true },
  { to: '/admin/invites', labelKey: 'admin.invites', icon: Mail },
  { to: '/admin/comments', labelKey: 'admin.comments', icon: MessageSquare },
  { to: '/admin/users', labelKey: 'admin.users', icon: Users },
  { to: '/admin/settings', labelKey: 'admin.settings', icon: Settings },
]

function isActive(link: (typeof links)[number]) {
  return link.exact ? route.path === link.to : route.path.startsWith(link.to)
}
</script>

<template>
  <div class="min-h-screen bg-background pb-16 md:pb-0">
    <header class="border-b border-border bg-surface/95 backdrop-blur">
      <div class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3">
        <div class="flex items-center gap-3">
          <RouterLink to="/" class="inline-flex items-center gap-2 text-sm text-muted no-underline hover:text-foreground">
            <ArrowLeft class="h-4 w-4" />
            {{ app.siteName }}
          </RouterLink>
          <span class="text-border">|</span>
          <span class="font-heading text-xl">{{ t('admin.title') }}</span>
        </div>
        <LanguageSwitcher />
      </div>
    </header>

    <div class="mx-auto flex max-w-6xl gap-8 px-4 py-8">
      <aside class="hidden w-48 shrink-0 md:block">
        <nav class="space-y-1" :aria-label="t('admin.title')">
          <RouterLink
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            class="shell-sidebar-link"
            :class="{ active: isActive(link) }"
          >
            <component :is="link.icon" class="h-4 w-4" aria-hidden="true" />
            {{ t(link.labelKey) }}
          </RouterLink>
        </nav>
      </aside>

      <main class="min-w-0 flex-1">
        <RouterView />
      </main>
    </div>

    <nav class="shell-mobile-nav md:hidden" :aria-label="t('admin.title')">
      <RouterLink
        v-for="link in links"
        :key="link.to"
        :to="link.to"
        :class="{ active: isActive(link) }"
      >
        <component :is="link.icon" class="h-5 w-5" aria-hidden="true" />
        {{ t(link.labelKey) }}
      </RouterLink>
    </nav>
  </div>
</template>
