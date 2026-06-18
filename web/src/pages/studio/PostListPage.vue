<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { Plus, Trash2 } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Post } from '@/types'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import VisibilityBadge from '@/components/VisibilityBadge.vue'

const posts = ref<Post[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    posts.value = await api.get<Post[]>('/author/posts')
  } finally {
    loading.value = false
  }
}

async function remove(id: number) {
  if (!confirm('Delete this post?')) return
  await api.del(`/author/posts/${id}`)
  posts.value = posts.value.filter((p) => p.id !== id)
}

onMounted(load)
</script>

<template>
  <div>
    <div class="mb-6 flex items-center justify-between">
      <h1 class="font-heading text-4xl">Posts</h1>
      <RouterLink to="/studio/posts/new" class="no-underline">
        <Button>
          <Plus class="h-4 w-4" aria-hidden="true" />
          New post
        </Button>
      </RouterLink>
    </div>

    <div v-if="loading" class="py-12 text-center text-muted">Loading…</div>
    <div v-else-if="posts.length === 0" class="py-12 text-center text-muted">No posts yet.</div>
    <div v-else class="overflow-x-auto rounded-lg border border-border">
      <table class="w-full min-w-[640px] text-sm">
        <thead class="bg-surface text-left text-muted">
          <tr>
            <th class="px-4 py-3 font-medium">Title</th>
            <th class="px-4 py-3 font-medium">Type</th>
            <th class="px-4 py-3 font-medium">Status</th>
            <th class="px-4 py-3 font-medium">Visibility</th>
            <th class="px-4 py-3 font-medium">Date</th>
            <th class="px-4 py-3 font-medium"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="post in posts" :key="post.id" class="border-t border-border">
            <td class="px-4 py-3">
              <RouterLink :to="`/studio/posts/${post.id}/edit`" class="text-accent underline">
                {{ post.title || post.slug }}
              </RouterLink>
            </td>
            <td class="px-4 py-3"><Badge>{{ post.type }}</Badge></td>
            <td class="px-4 py-3">
              <Badge :variant="post.status === 'published' ? 'success' : 'warning'">{{ post.status }}</Badge>
            </td>
            <td class="px-4 py-3"><VisibilityBadge :visibility="post.visibility" /></td>
            <td class="px-4 py-3 text-muted">{{ new Date(post.created_at).toLocaleDateString() }}</td>
            <td class="px-4 py-3">
              <Button variant="ghost" size="sm" aria-label="Delete" @click="remove(post.id)">
                <Trash2 class="h-4 w-4 text-danger" />
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
