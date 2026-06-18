<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/lib/api'
import PostCard from '@/components/PostCard.vue'
import MemeCard from '@/components/MemeCard.vue'
import type { Post, PostListResponse } from '@/types'

const route = useRoute()
const posts = ref<Post[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)

const postType = computed(() => {
  if (route.path === '/articles') return 'article'
  if (route.path === '/memes') return 'meme'
  return ''
})

const title = computed(() => {
  if (postType.value === 'article') return 'Articles'
  if (postType.value === 'meme') return 'Memes'
  return 'Feed'
})

async function load() {
  loading.value = true
  try {
    const params = new URLSearchParams({ page: String(page.value), size: '20' })
    if (postType.value) params.set('type', postType.value)
    const res = await api.get<PostListResponse>(`/posts?${params}`)
    posts.value = res.posts
    total.value = res.total
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">{{ title }}</h1>

    <div v-if="loading" class="py-12 text-center text-muted">Loading…</div>
    <div v-else-if="posts.length === 0" class="py-12 text-center text-muted">No posts yet.</div>
    <div v-else class="space-y-4">
      <template v-for="post in posts" :key="post.id">
        <PostCard v-if="post.type === 'article'" :post="post" />
        <MemeCard v-else :post="post" />
      </template>
    </div>

    <p v-if="total > 20" class="mt-6 text-center text-sm text-muted">
      Showing {{ posts.length }} of {{ total }} posts
    </p>
  </div>
</template>
