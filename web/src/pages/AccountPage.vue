<script setup lang="ts">
import { computed } from 'vue'
import { User, Shield, PenLine } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'

const auth = useAuthStore()
const app = useAppStore()

const roleLabel = computed(() => {
  switch (auth.role) {
    case 'admin':
      return 'Administrator'
    case 'author':
      return 'Author'
    default:
      return 'Member'
  }
})
</script>

<template>
  <div class="mx-auto max-w-lg space-y-6">
    <h1 class="font-heading text-4xl">Account</h1>

    <Card padding="md" class="space-y-4">
      <div class="flex items-center gap-4">
        <div class="flex h-14 w-14 items-center justify-center rounded-full bg-accent-soft">
          <User class="h-7 w-7 text-accent" aria-hidden="true" />
        </div>
        <div>
          <p class="font-heading text-2xl">{{ auth.user?.display_name || auth.user?.username }}</p>
          <p class="text-sm text-muted">@{{ auth.user?.username }}</p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <Badge>{{ roleLabel }}</Badge>
        <Shield v-if="auth.isAdmin" class="h-4 w-4 text-accent" aria-hidden="true" />
        <PenLine v-else-if="auth.isAuthor" class="h-4 w-4 text-accent" aria-hidden="true" />
      </div>
    </Card>

    <Card padding="md" class="space-y-3">
      <h2 class="font-heading text-xl">Appearance</h2>
      <p class="text-sm text-muted">Theme preference for {{ app.siteName }}</p>
      <div class="flex flex-wrap gap-2">
        <Button
          :variant="app.theme === 'light' ? 'primary' : 'secondary'"
          size="sm"
          @click="app.setTheme('light')"
        >
          Light
        </Button>
        <Button
          :variant="app.theme === 'dark' ? 'primary' : 'secondary'"
          size="sm"
          @click="app.setTheme('dark')"
        >
          Dark
        </Button>
        <Button
          :variant="app.theme === 'system' ? 'primary' : 'secondary'"
          size="sm"
          @click="app.setTheme('system')"
        >
          System
        </Button>
      </div>
    </Card>

    <Button variant="danger" @click="auth.logout()">Sign out</Button>
  </div>
</template>
