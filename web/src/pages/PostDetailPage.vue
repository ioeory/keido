<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Calendar, Pencil } from 'lucide-vue-next'
import { api } from '@/lib/api'
import PostMarkdown from '@/components/PostMarkdown.vue'
import { ApiError } from '@/types'
import type { Post } from '@/types'
import UnlockPrompt from '@/components/UnlockPrompt.vue'
import CommentThread from '@/components/CommentThread.vue'
import PostAnnotationPanel from '@/components/PostAnnotationPanel.vue'
import PostQuickEditModal from '@/components/PostQuickEditModal.vue'
import VisibilityBadge from '@/components/VisibilityBadge.vue'
import AuthorChip from '@/components/AuthorChip.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import { useAuthStore } from '@/stores/auth'
import { mediaUrl } from '@/lib/mediaUrl'
import { postTypeLabelKey } from '@/lib/postLabels'

const route = useRoute()
const auth = useAuthStore()
const { t } = useI18n()
const post = ref<Post | null>(null)
const locked = ref(false)
const lockVisibility = ref<string>()
const error = ref('')
const loading = ref(true)
const bodyRef = ref<HTMLElement | null>(null)
const selectedQuote = ref('')
const quickEditOpen = ref(false)

const isMeme = computed(() => post.value?.type === 'meme')

const tags = computed(() => {
  if (!post.value?.tags) return []
  if (Array.isArray(post.value.tags)) return post.value.tags
  try {
    return JSON.parse(post.value.tags as string) as string[]
  } catch {
    return []
  }
})

const dateStr = computed(() => {
  if (!post.value) return ''
  return new Date(post.value.published_at || post.value.created_at).toLocaleDateString()
})

const memeCaption = computed(() => post.value?.body?.trim() ?? '')

const isAuthor = computed(() =>
  auth.isLoggedIn &&
  auth.user &&
  post.value?.author_id != null &&
  auth.user.id === post.value.author_id &&
  auth.isAuthor,
)

async function load() {
  loading.value = true
  error.value = ''
  locked.value = false
  post.value = null
  selectedQuote.value = ''
  try {
    post.value = await api.get<Post>(`/posts/${route.params.slug}`)
  } catch (e) {
    if (e instanceof ApiError && e.status === 403) {
      locked.value = true
      lockVisibility.value = e.visibility ?? 'password'
      error.value = e.message
    } else {
      error.value = e instanceof ApiError ? e.message : t('post.notFound')
    }
  } finally {
    loading.value = false
  }
}

function onTextSelect() {
  if (!auth.isLoggedIn || isMeme.value) return
  const sel = window.getSelection()
  const text = sel?.toString().trim() ?? ''
  if (!text || !bodyRef.value) return
  const anchor = sel?.anchorNode
  if (!anchor || !bodyRef.value.contains(anchor)) return
  selectedQuote.value = text
}

function scrollToAnnotations() {
  document.getElementById('annotations')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function onQuickSaved() {
  void load()
}

onMounted(load)
</script>

<template>
  <article v-if="post" class="mx-auto max-w-3xl" :class="{ 'max-w-2xl': isMeme }">
    <header class="post-hero mb-8">
      <div class="mb-4 flex flex-wrap items-center gap-2">
        <Badge>{{ t(postTypeLabelKey(post.type)) }}</Badge>
        <VisibilityBadge :visibility="post.visibility" />
        <router-link
          v-for="tag in tags"
          :key="tag"
          :to="`/articles?tag=${encodeURIComponent(tag)}`"
          class="tag-pill no-underline"
        >
          #{{ tag }}
        </router-link>
        <Button
          v-if="isAuthor"
          variant="secondary"
          size="sm"
          class="ml-auto"
          @click="quickEditOpen = true"
        >
          <Pencil class="h-4 w-4" aria-hidden="true" />
          {{ t('post.quickEdit') }}
        </Button>
      </div>

      <template v-if="!isMeme">
        <h1 class="font-heading text-4xl leading-tight sm:text-5xl">
          {{ post.title || t('post.untitled') }}
        </h1>
      </template>

      <div class="flex flex-wrap items-center gap-4 text-sm text-muted" :class="{ 'mt-4': !isMeme }">
        <AuthorChip v-if="post.author_username || post.author_display_name" :post="post" />
        <time class="inline-flex items-center gap-1.5">
          <Calendar class="h-4 w-4 shrink-0 text-accent/70" aria-hidden="true" />
          {{ dateStr }}
        </time>
      </div>
    </header>

    <template v-if="isMeme">
      <div v-if="post.cover_image" class="keido-media-frame mb-6 overflow-hidden">
        <img :src="mediaUrl(post.cover_image)" alt="" class="w-full object-contain" />
      </div>
      <p
        v-if="memeCaption"
        class="meme-caption"
        :class="post.cover_image ? 'meme-caption-below' : 'meme-caption-primary'"
      >
        {{ memeCaption }}
      </p>
    </template>

    <template v-else>
      <div v-if="post.cover_image" class="keido-media-frame mb-8 overflow-hidden">
        <img :src="post.cover_image" :alt="post.title" class="w-full" />
      </div>

      <div ref="bodyRef" class="relative" @mouseup="onTextSelect">
        <PostMarkdown v-if="post.body" :content="post.body" />
        <div
          v-if="selectedQuote && auth.isLoggedIn"
          class="annotation-selection-bar"
          role="status"
        >
          <span class="truncate text-sm text-muted">「{{ selectedQuote.slice(0, 48) }}{{ selectedQuote.length > 48 ? '…' : '' }}」</span>
          <Button variant="primary" size="sm" class="shrink-0" @click="scrollToAnnotations">
            {{ t('annotation.addForSelection') }}
          </Button>
        </div>
      </div>

      <PostAnnotationPanel
        :post-id="post.id"
        :quote="selectedQuote"
        @quote-used="selectedQuote = ''"
      />
    </template>

    <CommentThread :post-id="post.id" />

    <PostQuickEditModal
      :open="quickEditOpen"
      :post-id="post.id"
      @close="quickEditOpen = false"
      @saved="onQuickSaved"
    />
  </article>

  <UnlockPrompt
    v-else-if="locked"
    :slug="route.params.slug as string"
    :visibility="lockVisibility"
    @unlocked="load"
  />

  <LoadingSkeleton v-else-if="loading" :lines="3" />
  <div v-else class="py-20 text-center text-muted">
    <p>{{ error || t('post.notFound') }}</p>
  </div>
</template>

<style scoped>
.meme-caption {
  margin: 0 0 2rem;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
}

.meme-caption-primary {
  padding: 1.25rem 1.5rem;
  border: 1px solid var(--keido-border);
  border-radius: var(--radius-lg);
  background: color-mix(in srgb, var(--keido-surface) 75%, var(--keido-background));
  font-size: clamp(1.0625rem, 2.5vw, 1.375rem);
  color: var(--keido-foreground);
}

.meme-caption-below {
  text-align: center;
  font-size: 1.125rem;
  color: var(--keido-muted);
}

.annotation-selection-bar {
  position: sticky;
  bottom: 1rem;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-top: 1rem;
  padding: 0.625rem 0.875rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--keido-accent);
  background: var(--keido-surface);
  box-shadow: var(--shadow-md);
}
</style>
