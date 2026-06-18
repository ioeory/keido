<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { FileText, Kanban, MessageSquare, Image } from 'lucide-vue-next'
import { api } from '@/lib/api'
import Card from '@/components/ui/Card.vue'

const postCount = ref(0)
const taskCount = ref(0)
const pendingComments = ref(0)

onMounted(async () => {
  const [posts, tasks, comments] = await Promise.all([
    api.get<unknown[]>('/author/posts'),
    api.get<{ status: string }[]>('/author/tasks'),
    api.get<unknown[]>('/admin/comments?status=pending').catch(() => []),
  ])
  postCount.value = posts.length
  taskCount.value = tasks.filter((t) => t.status !== 'done').length
  pendingComments.value = comments.length
})

const links = [
  { to: '/studio/posts', label: 'Manage posts', icon: FileText },
  { to: '/studio/tasks', label: 'Task board', icon: Kanban },
  { to: '/studio/media', label: 'Media library', icon: Image },
]
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">Studio</h1>

    <div class="mb-8 grid gap-4 sm:grid-cols-3">
      <Card padding="md" class="text-center">
        <p class="font-heading text-4xl text-accent">{{ postCount }}</p>
        <p class="text-sm text-muted">Posts</p>
      </Card>
      <Card padding="md" class="text-center">
        <p class="font-heading text-4xl text-accent">{{ taskCount }}</p>
        <p class="text-sm text-muted">Active tasks</p>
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
      <RouterLink
        v-if="pendingComments > 0"
        to="/admin/comments"
        class="inline-flex items-center gap-2 rounded-md border border-border bg-surface px-4 py-2 text-sm no-underline hover:border-accent"
      >
        <MessageSquare class="h-4 w-4 text-accent" aria-hidden="true" />
        Moderate comments
      </RouterLink>
    </div>
  </div>
</template>
