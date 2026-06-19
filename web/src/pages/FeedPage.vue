<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { FileText, ImageIcon } from 'lucide-vue-next'
import { api } from '@/lib/api'
import PostCard from '@/components/PostCard.vue'
import MemeCard from '@/components/MemeCard.vue'
import FeedHero from '@/components/FeedHero.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import QuickCreateActions from '@/components/QuickCreateActions.vue'
import Button from '@/components/ui/Button.vue'
import { useAuthStore } from '@/stores/auth'
import type { Post, PostListResponse } from '@/types'

const PAGE_SIZE = 20

const route = useRoute()
const auth = useAuthStore()
const { t } = useI18n()
const posts = ref<Post[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)
const loadingMore = ref(false)

const postType = computed(() => {
  if (route.name === 'articles') return 'article'
  if (route.name === 'memes') return 'meme'
  return '' as const
})

const visiblePosts = computed(() => {
  if (postType.value === 'article') return posts.value.filter((p) => p.type === 'article')
  if (postType.value === 'meme') return posts.value.filter((p) => p.type === 'meme')
  return posts.value
})

const featuredPost = computed(() =>
  postType.value === '' && visiblePosts.value.length > 0 ? visiblePosts.value[0] : null,
)

const restPosts = computed(() =>
  featuredPost.value ? visiblePosts.value.slice(1) : visiblePosts.value,
)

const hasMore = computed(() => posts.value.length < total.value)

async function load(append = false) {
  if (append) loadingMore.value = true
  else loading.value = true
  try {
    const params = new URLSearchParams({ page: String(page.value), size: String(PAGE_SIZE) })
    if (postType.value) params.set('type', postType.value)
    const res = await api.get<PostListResponse>(`/posts?${params}`)
    posts.value = append ? [...posts.value, ...res.posts] : res.posts
    total.value = res.total
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

async function loadMore() {
  if (!hasMore.value || loadingMore.value || loading.value) return
  page.value += 1
  await load(true)
}

watch(
  () => route.name,
  () => {
    page.value = 1
    void load(false)
  },
  { immediate: true },
)
</script>

<template>
  <div class="feed-page">
    <FeedHero :channel="postType" :total="total" :loading="loading && !loadingMore">
      <template #actions>
        <QuickCreateActions :context="postType" />
      </template>
    </FeedHero>

    <LoadingSkeleton v-if="loading" class="feed-loading" :lines="4" />

    <div v-else-if="visiblePosts.length === 0" class="feed-empty">
      <EmptyState
        :message="auth.isAuthor ? t('feed.noPostsAuthor') : t('feed.noPosts')"
        :icon="postType === 'meme' ? ImageIcon : FileText"
      />
      <QuickCreateActions :context="postType" layout="stacked" />
    </div>

    <template v-else>
      <section v-if="featuredPost" class="feed-featured" aria-label="Featured">
        <PostCard v-if="featuredPost.type === 'article'" :post="featuredPost" featured />
        <MemeCard v-else :post="featuredPost" featured />
      </section>

      <section
        class="feed-list"
        :class="postType === 'meme' ? 'feed-list-meme' : 'feed-list-article'"
        :aria-label="t('feed.title')"
      >
        <template v-for="(post, index) in restPosts" :key="post.id">
          <div class="feed-list-item" :style="{ '--feed-i': index }">
            <PostCard v-if="post.type === 'article'" :post="post" />
            <MemeCard v-else :post="post" />
          </div>
        </template>
      </section>

      <div v-if="hasMore || posts.length > 0" class="feed-pagination">
        <p class="feed-more">
          {{ t('feed.showing', { count: visiblePosts.length, total }) }}
        </p>
        <Button
          v-if="hasMore"
          variant="secondary"
          size="sm"
          :disabled="loadingMore"
          @click="loadMore"
        >
          {{ loadingMore ? t('feed.loadingMore') : t('feed.loadMore') }}
        </Button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.feed-page {
  display: flex;
  flex-direction: column;
  gap: 1.75rem;
}

.feed-loading {
  margin-top: 0.25rem;
}

.feed-empty {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.feed-featured {
  margin-top: -0.25rem;
}

.feed-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.feed-list-meme {
  display: grid;
  gap: 1rem;
}

@media (min-width: 640px) {
  .feed-list-meme {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.feed-list-item {
  animation: feed-rise 0.45s ease both;
  animation-delay: calc(var(--feed-i, 0) * 55ms);
}

.feed-pagination {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.75rem;
}

.feed-more {
  margin: 0;
  text-align: center;
  font-size: 0.8125rem;
  color: var(--keido-muted);
}

@keyframes feed-rise {
  from {
    opacity: 0;
    transform: translateY(0.625rem);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .feed-list-item {
    animation: none;
  }
}
</style>
