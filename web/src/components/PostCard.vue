<script setup lang="ts">
import { computed } from 'vue'
import { FileText } from 'lucide-vue-next'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import AuthorChip from '@/components/AuthorChip.vue'
import type { Post } from '@/types'

const props = defineProps<{ post: Post }>()

const tags = computed(() => {
  if (Array.isArray(props.post.tags)) return props.post.tags
  try {
    return JSON.parse(props.post.tags as string) as string[]
  } catch {
    return []
  }
})

const date = computed(() =>
  new Date(props.post.published_at || props.post.created_at).toLocaleDateString(),
)
</script>

<template>
  <Card hover glow accent padding="md" class="group">
    <router-link :to="`/p/${post.slug}`" class="block space-y-3 no-underline">
      <div class="flex flex-wrap items-center gap-2">
        <Badge>{{ post.type }}</Badge>
        <span v-for="tag in tags.slice(0, 3)" :key="tag" class="tag-pill tag-pill-sm">#{{ tag }}</span>
      </div>
      <div v-if="post.cover_image" class="keido-media-frame overflow-hidden">
        <img
          :src="post.cover_image"
          :alt="post.title"
          class="h-48 w-full object-cover transition-transform duration-200 group-hover:scale-[1.02]"
        />
      </div>
      <div class="flex items-start gap-3">
        <FileText class="mt-1 h-5 w-5 shrink-0 text-accent" aria-hidden="true" />
        <div class="min-w-0 flex-1">
          <h2 class="font-heading text-2xl leading-tight transition-colors group-hover:text-accent">
            {{ post.title }}
          </h2>
          <p v-if="post.excerpt" class="mt-2 text-sm text-muted line-clamp-2">{{ post.excerpt }}</p>
        </div>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
        <AuthorChip v-if="post.author_username || post.author_display_name" :post="post" size="sm" />
        <time class="text-xs text-muted">{{ date }}</time>
      </div>
    </router-link>
  </Card>
</template>
