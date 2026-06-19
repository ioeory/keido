<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ImageIcon } from 'lucide-vue-next'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import AuthorChip from '@/components/AuthorChip.vue'
import { postTypeLabelKey } from '@/lib/postLabels'
import type { Post } from '@/types'

const props = defineProps<{ post: Post; featured?: boolean }>()
const { t } = useI18n()

const date = computed(() =>
  new Date(props.post.published_at || props.post.created_at).toLocaleDateString(),
)

const caption = computed(() => props.post.body?.trim() ?? '')

const captionPreview = computed(() => {
  const text = caption.value
  const limit = props.featured ? 420 : 280
  if (text.length <= limit) return text
  return `${text.slice(0, limit)}…`
})
</script>

<template>
  <Card hover glow accent padding="sm" class="group" :class="{ 'meme-card-featured': featured }">
    <router-link :to="`/p/${post.slug}`" class="block space-y-3 no-underline">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <Badge>{{ t(postTypeLabelKey('meme')) }}</Badge>
        <AuthorChip v-if="post.author_username || post.author_display_name" :post="post" size="sm" />
      </div>

      <div v-if="post.cover_image" class="keido-media-frame overflow-hidden">
        <img
          :src="post.cover_image"
          alt=""
          class="w-full object-contain"
          :class="featured ? 'max-h-[28rem]' : 'max-h-80'"
        />
      </div>

      <div
        v-else-if="caption"
        class="meme-card-text"
        :class="{ 'meme-card-text-featured': featured }"
      >
        <p class="meme-card-text-body">{{ captionPreview }}</p>
      </div>

      <div v-else class="meme-card-empty">
        <ImageIcon class="h-8 w-8" aria-hidden="true" />
      </div>

      <p
        v-if="post.cover_image && caption"
        class="text-sm leading-relaxed text-muted line-clamp-2"
      >
        {{ caption }}
      </p>

      <p v-if="post.title" class="font-heading text-xl transition-colors group-hover:text-accent">{{ post.title }}</p>
      <time class="block text-xs text-muted">{{ date }}</time>
    </router-link>
  </Card>
</template>

<style scoped>
.meme-card-text {
  min-height: 5.5rem;
  padding: 1rem 1.125rem;
  border: 1px solid color-mix(in srgb, var(--keido-border) 80%, transparent);
  border-radius: var(--radius-md);
  background: color-mix(in srgb, var(--keido-surface) 70%, var(--keido-background));
}

.meme-card-text-featured {
  min-height: 7rem;
  padding: 1.25rem 1.375rem;
}

.meme-card-text-body {
  margin: 0;
  font-size: 0.9375rem;
  line-height: 1.6;
  color: var(--keido-foreground);
  white-space: pre-wrap;
  word-break: break-word;
}

.meme-card-text-featured .meme-card-text-body {
  font-size: 1.0625rem;
}

.meme-card-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 5.5rem;
  border: 1px dashed var(--keido-border);
  border-radius: var(--radius-md);
  color: var(--keido-muted);
}
</style>
