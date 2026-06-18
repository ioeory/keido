<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { FileText, Kanban, MessageSquare, Image } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Task } from '@/types'
import { asArray } from '@/lib/array'
import PageHeader from '@/components/ui/PageHeader.vue'
import StatCard from '@/components/ui/StatCard.vue'

const { t } = useI18n()
const postCount = ref(0)
const taskCount = ref(0)
const pendingComments = ref(0)

onMounted(async () => {
  try {
    const [posts, tasks, comments] = await Promise.all([
      api.getList<unknown>('/author/posts'),
      api.getList<Task>('/author/tasks'),
      api.getList<unknown>('/admin/comments?status=pending').catch(() => []),
    ])
    postCount.value = posts.length
    taskCount.value = asArray(tasks).filter((t) => t.status !== 'done').length
    pendingComments.value = comments.length
  } catch {
    /* keep zeros */
  }
})

const links = [
  { to: '/studio/posts', labelKey: 'studio.managePosts', icon: FileText },
  { to: '/studio/tasks', labelKey: 'studio.taskBoard', icon: Kanban },
  { to: '/studio/media', labelKey: 'studio.mediaLibrary', icon: Image },
]
</script>

<template>
  <div>
    <PageHeader :title="t('studio.title')" />

    <div class="mb-8 grid gap-4 sm:grid-cols-3">
      <StatCard :value="postCount" :label="t('studio.posts')" :icon="FileText" />
      <StatCard :value="taskCount" :label="t('studio.activeTasks')" :icon="Kanban" />
      <StatCard :value="pendingComments" :label="t('studio.pendingComments')" :icon="MessageSquare" />
    </div>

    <div class="flex flex-wrap gap-3">
      <RouterLink v-for="link in links" :key="link.to" :to="link.to" class="panel-link">
        <component :is="link.icon" class="h-4 w-4 text-accent" aria-hidden="true" />
        {{ t(link.labelKey) }}
      </RouterLink>
      <RouterLink
        v-if="pendingComments > 0"
        to="/admin/comments"
        class="panel-link"
      >
        <MessageSquare class="h-4 w-4 text-accent" aria-hidden="true" />
        {{ t('studio.moderateComments') }}
      </RouterLink>
    </div>
  </div>
</template>
