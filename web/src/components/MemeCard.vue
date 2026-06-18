<script setup lang="ts">
import { computed } from 'vue'
import { ImageIcon } from 'lucide-vue-next'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import AuthorChip from '@/components/AuthorChip.vue'
import type { Post } from '@/types'

const props = defineProps<{ post: Post }>()

const date = computed(() =>
  new Date(props.post.published_at || props.post.created_at).toLocaleDateString(),
)
</script>

<template>
  <Card hover glow accent padding="sm" class="group">
    <router-link :to="`/p/${post.slug}`" class="block space-y-3 no-underline">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <Badge>meme</Badge>
        <AuthorChip v-if="post.author_username || post.author_display_name" :post="post" size="sm" />
      </div>
      <div v-if="post.cover_image" class="keido-media-frame overflow-hidden">
        <img :src="post.cover_image" alt="" class="max-h-80 w-full object-contain" />
      </div>
      <div v-else-if="post.body" class="rounded-md border border-border/60 bg-background/50 p-4 text-sm leading-relaxed">
        {{ post.body.slice(0, 280) }}{{ post.body.length > 280 ? '…' : '' }}
      </div>
      <div v-else class="flex items-center justify-center rounded-md border border-dashed border-border py-12 text-muted">
        <ImageIcon class="h-8 w-8" aria-hidden="true" />
      </div>
      <p v-if="post.title" class="font-heading text-xl transition-colors group-hover:text-accent">{{ post.title }}</p>
      <time class="block text-xs text-muted">{{ date }}</time>
    </router-link>
  </Card>
</template>
