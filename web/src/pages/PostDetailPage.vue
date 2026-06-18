<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { Calendar, User } from 'lucide-vue-next'
import { api } from '@/lib/api'
import { renderMarkdown } from '@/lib/markdown'
import { ApiError } from '@/types'
import type { Post } from '@/types'
import UnlockPrompt from '@/components/UnlockPrompt.vue'
import CommentThread from '@/components/CommentThread.vue'
import VisibilityBadge from '@/components/VisibilityBadge.vue'
import Badge from '@/components/ui/Badge.vue'

const route = useRoute()
const post = ref<Post | null>(null)
const locked = ref(false)
const lockVisibility = ref<string>()
const error = ref('')
const loading = ref(true)

const htmlBody = computed(() => (post.value?.body ? renderMarkdown(post.value.body) : ''))

async function load() {
  loading.value = true
  error.value = ''
  locked.value = false
  post.value = null
  try {
    post.value = await api.get<Post>(`/posts/${route.params.slug}`)
  } catch (e) {
    if (e instanceof ApiError && e.status === 403) {
      locked.value = true
      lockVisibility.value = e.visibility ?? 'password'
      error.value = e.message
    } else {
      error.value = e instanceof ApiError ? e.message : 'Post not found'
    }
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <article v-if="post" class="mx-auto max-w-3xl">
    <div class="mb-4 flex flex-wrap items-center gap-2">
      <Badge>{{ post.type }}</Badge>
      <VisibilityBadge :visibility="post.visibility" />
    </div>
    <h1 class="font-heading text-5xl leading-tight">{{ post.title || 'Untitled' }}</h1>
    <div class="mt-3 flex items-center gap-4 text-sm text-muted">
      <span v-if="post.author_id" class="inline-flex items-center gap-1">
        <User class="h-4 w-4" aria-hidden="true" />
        Author #{{ post.author_id }}
      </span>
      <time class="inline-flex items-center gap-1">
        <Calendar class="h-4 w-4" aria-hidden="true" />
        {{ new Date(post.published_at || post.created_at).toLocaleDateString() }}
      </time>
    </div>
    <div v-if="post.cover_image" class="my-6 overflow-hidden rounded-lg">
      <img :src="post.cover_image" :alt="post.title" class="w-full" />
    </div>
    <div class="prose max-w-none" v-html="htmlBody" />
    <CommentThread :post-id="post.id" />
  </article>

  <UnlockPrompt
    v-else-if="locked"
    :slug="route.params.slug as string"
    :visibility="lockVisibility"
    @unlocked="load"
  />

  <div v-else-if="loading" class="py-20 text-center text-muted">Loading…</div>
  <div v-else class="py-20 text-center text-muted">
    <p>{{ error || 'Post not found' }}</p>
  </div>
</template>
