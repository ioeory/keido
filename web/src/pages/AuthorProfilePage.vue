<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { User } from 'lucide-vue-next'
import { api } from '@/lib/api'
import PostCard from '@/components/PostCard.vue'
import MemeCard from '@/components/MemeCard.vue'
import type { Post, PostListResponse } from '@/types'

const route = useRoute()
const posts = ref<Post[]>([])
const loading = ref(true)

const username = computed(() => route.params.username as string)

async function load() {
  loading.value = true
  try {
    const res = await api.get<PostListResponse>(
      `/posts?author=${encodeURIComponent(username.value)}&size=50`,
    )
    posts.value = res.posts
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="mb-8 flex items-center gap-3">
      <div class="flex h-14 w-14 items-center justify-center rounded-full bg-accent-soft">
        <User class="h-7 w-7 text-accent" aria-hidden="true" />
      </div>
      <div>
        <h1 class="font-heading text-4xl">@{{ username }}</h1>
        <p class="text-sm text-muted">Author profile</p>
      </div>
    </div>

    <div v-if="loading" class="py-12 text-center text-muted">Loading…</div>
    <div v-else-if="posts.length === 0" class="py-12 text-center text-muted">No public posts yet.</div>
    <div v-else class="space-y-4">
      <template v-for="post in posts" :key="post.id">
        <PostCard v-if="post.type === 'article'" :post="post" />
        <MemeCard v-else :post="post" />
      </template>
    </div>
  </div>
</template>
