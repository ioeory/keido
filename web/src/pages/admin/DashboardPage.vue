<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { Mail, MessageSquare, Users, Settings } from 'lucide-vue-next'
import { api } from '@/lib/api'
import Card from '@/components/ui/Card.vue'

const userCount = ref(0)
const inviteCount = ref(0)
const pendingComments = ref(0)

onMounted(async () => {
  const [users, invites, comments] = await Promise.all([
    api.get<unknown[]>('/admin/users'),
    api.get<unknown[]>('/admin/invites'),
    api.get<unknown[]>('/admin/comments?status=pending'),
  ])
  userCount.value = users.length
  inviteCount.value = invites.length
  pendingComments.value = comments.length
})

const links = [
  { to: '/admin/invites', label: 'Manage invites', icon: Mail },
  { to: '/admin/comments', label: 'Moderate comments', icon: MessageSquare },
  { to: '/admin/users', label: 'Manage users', icon: Users },
  { to: '/admin/settings', label: 'Site settings', icon: Settings },
]
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">Admin</h1>

    <div class="mb-8 grid gap-4 sm:grid-cols-3">
      <Card padding="md" class="text-center">
        <p class="font-heading text-4xl text-accent">{{ userCount }}</p>
        <p class="text-sm text-muted">Users</p>
      </Card>
      <Card padding="md" class="text-center">
        <p class="font-heading text-4xl text-accent">{{ inviteCount }}</p>
        <p class="text-sm text-muted">Invites</p>
      </Card>
      <Card padding="md" class="text-center">
        <p class="font-heading text-4xl text-accent">{{ pendingComments }}</p>
        <p class="text-sm text-muted">Pending comments</p>
      </Card>
    </div>

    <div class="flex flex-wrap gap-3">
      <RouterLink
        v-for="link in links"
        :key="link.to"
        :to="link.to"
        class="inline-flex items-center gap-2 rounded-md border border-border bg-surface px-4 py-2 text-sm no-underline hover:border-accent"
      >
        <component :is="link.icon" class="h-4 w-4 text-accent" aria-hidden="true" />
        {{ link.label }}
      </RouterLink>
    </div>
  </div>
</template>
