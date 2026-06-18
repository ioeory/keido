<script setup lang="ts">
import { RouterLink, RouterView, useRoute } from 'vue-router'
import {
  LayoutDashboard,
  Mail,
  MessageSquare,
  Users,
  Settings,
  ArrowLeft,
} from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'

const app = useAppStore()
const route = useRoute()

const links = [
  { to: '/admin', label: 'Dashboard', icon: LayoutDashboard, exact: true },
  { to: '/admin/invites', label: 'Invites', icon: Mail },
  { to: '/admin/comments', label: 'Comments', icon: MessageSquare },
  { to: '/admin/users', label: 'Users', icon: Users },
  { to: '/admin/settings', label: 'Settings', icon: Settings },
]
</script>

<template>
  <div class="min-h-screen bg-background">
    <header class="border-b border-border bg-surface">
      <div class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3">
        <div class="flex items-center gap-3">
          <RouterLink to="/" class="inline-flex items-center gap-2 text-sm text-muted no-underline hover:text-foreground">
            <ArrowLeft class="h-4 w-4" />
            {{ app.siteName }}
          </RouterLink>
          <span class="text-border">|</span>
          <span class="font-heading text-xl">Admin</span>
        </div>
      </div>
    </header>

    <div class="mx-auto flex max-w-6xl gap-8 px-4 py-8">
      <aside class="hidden w-48 shrink-0 md:block">
        <nav class="space-y-1" aria-label="Admin">
          <RouterLink
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            class="flex items-center gap-2 rounded-md px-3 py-2 text-sm no-underline hover:bg-surface"
            :class="{
              'bg-surface text-accent font-medium':
                link.exact ? route.path === link.to : route.path.startsWith(link.to),
            }"
          >
            <component :is="link.icon" class="h-4 w-4" aria-hidden="true" />
            {{ link.label }}
          </RouterLink>
        </nav>
      </aside>

      <main class="min-w-0 flex-1">
        <RouterView />
      </main>
    </div>
  </div>
</template>
