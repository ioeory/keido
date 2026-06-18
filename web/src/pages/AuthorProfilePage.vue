<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api } from '@/lib/api'
import { authorInitial, authorLabel } from '@/lib/author'
import PostCard from '@/components/PostCard.vue'
import MemeCard from '@/components/MemeCard.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import type { Post, PostListResponse } from '@/types'

const route = useRoute()
const { t } = useI18n()
const posts = ref<Post[]>([])
const loading = ref(true)

const username = computed(() => route.params.username as string)

const profileName = computed(() => {
  const first = posts.value[0]
  if (first) return authorLabel(first)
  return username.value
})

const profileInitial = computed(() => {
  const first = posts.value[0]
  if (first) return authorInitial(first)
  return username.value.charAt(0).toUpperCase()
})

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

watch(() => route.params.username, load, { immediate: true })
</script>

<template>
  <div>
    <header class="post-hero mb-8 flex items-center gap-4">
      <div class="author-chip-avatar author-chip-avatar-lg" aria-hidden="true">{{ profileInitial }}</div>
      <div>
        <h1 class="font-heading text-3xl sm:text-4xl">{{ profileName }}</h1>
        <p class="text-sm text-muted">@{{ username }}</p>
        <p v-if="!loading && posts.length" class="mt-1 text-xs text-muted">
          {{ t('author.postCount', { count: posts.length }) }}
        </p>
      </div>
    </header>

    <LoadingSkeleton v-if="loading" :lines="3" />
    <EmptyState v-else-if="posts.length === 0" :message="t('author.noPosts')" />
    <div v-else class="space-y-4">
      <template v-for="post in posts" :key="post.id">
        <PostCard v-if="post.type === 'article'" :post="post" />
        <MemeCard v-else :post="post" />
      </template>
    </div>
  </div>
</template>
