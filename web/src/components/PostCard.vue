<script setup lang="ts">
import { computed } from 'vue'
import { FileText } from 'lucide-vue-next'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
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
  <Card hover padding="md" class="group">
    <router-link :to="`/p/${post.slug}`" class="block space-y-3 no-underline">
      <div class="flex items-center gap-2">
        <Badge>{{ post.type }}</Badge>
        <span v-for="tag in tags.slice(0, 3)" :key="tag" class="text-xs text-muted">#{{ tag }}</span>
      </div>
      <div v-if="post.cover_image" class="overflow-hidden rounded-md">
        <img :src="post.cover_image" :alt="post.title" class="h-48 w-full object-cover transition-transform group-hover:scale-[1.02]" />
      </div>
      <div class="flex items-start gap-2">
        <FileText class="mt-1 h-5 w-5 shrink-0 text-accent" aria-hidden="true" />
        <div>
          <h2 class="font-heading text-2xl leading-tight transition-colors group-hover:text-accent">
            {{ post.title }}
          </h2>
          <p v-if="post.excerpt" class="mt-2 text-sm text-muted line-clamp-2">{{ post.excerpt }}</p>
        </div>
      </div>
      <time class="block text-xs text-muted">{{ date }}</time>
    </router-link>
  </Card>
</template>
