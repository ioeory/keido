<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { FileText, ImageIcon } from 'lucide-vue-next'
import { api } from '@/lib/api'
import PostCard from '@/components/PostCard.vue'
import MemeCard from '@/components/MemeCard.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import QuickCreateActions from '@/components/QuickCreateActions.vue'
import { useAuthStore } from '@/stores/auth'
import type { Post, PostListResponse } from '@/types'

const route = useRoute()
const auth = useAuthStore()
const { t } = useI18n()
const posts = ref<Post[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)

const postType = computed(() => {
  if (route.name === 'articles') return 'article'
  if (route.name === 'memes') return 'meme'
  return ''
})

const title = computed(() => {
  if (postType.value === 'article') return t('feed.articles')
  if (postType.value === 'meme') return t('feed.memes')
  return t('feed.title')
})

const subtitle = computed(() => {
  if (postType.value === 'article') return t('feed.articlesHint')
  if (postType.value === 'meme') return t('feed.memesHint')
  return t('feed.allHint')
})

const visiblePosts = computed(() => {
  if (postType.value === 'article') return posts.value.filter((p) => p.type === 'article')
  if (postType.value === 'meme') return posts.value.filter((p) => p.type === 'meme')
  return posts.value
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

watch(() => route.name, () => {
  page.value = 1
  load()
}, { immediate: true })
</script>

<template>
  <div>
    <PageHeader :title="title" :subtitle="subtitle">
      <template #actions>
        <QuickCreateActions :context="postType" />
      </template>
    </PageHeader>

    <LoadingSkeleton v-if="loading" :lines="4" />
    <div v-else-if="visiblePosts.length === 0" class="space-y-2">
      <EmptyState
        :message="auth.isAuthor ? t('feed.noPostsAuthor') : t('feed.noPosts')"
        :icon="postType === 'meme' ? ImageIcon : FileText"
      />
      <QuickCreateActions :context="postType" layout="stacked" />
    </div>
    <div
      v-else
      :class="postType === 'meme' ? 'grid gap-4 sm:grid-cols-2' : 'space-y-4'"
    >
      <template v-for="post in visiblePosts" :key="post.id">
        <PostCard v-if="post.type === 'article'" :post="post" />
        <MemeCard v-else :post="post" />
      </template>
    </div>

    <p v-if="!loading && total > 20" class="mt-6 text-center text-sm text-muted">
      {{ t('feed.showing', { count: visiblePosts.length, total }) }}
    </p>
  </div>
</template>
