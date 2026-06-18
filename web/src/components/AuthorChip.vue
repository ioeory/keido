<script setup lang="ts">
import { computed } from 'vue'
import { authorInitial, authorLabel } from '@/lib/author'
import type { Post } from '@/types'

const props = defineProps<{
  post: Pick<Post, 'author_display_name' | 'author_username'>
  size?: 'sm' | 'md'
}>()

const label = computed(() => authorLabel(props.post))
const initial = computed(() => authorInitial(props.post))
const username = computed(() => props.post.author_username)
</script>

<template>
  <router-link
    v-if="username && label"
    :to="`/authors/${username}`"
    class="author-chip no-underline"
    :class="size === 'sm' ? 'author-chip-sm' : 'author-chip-md'"
  >
    <span class="author-chip-avatar" aria-hidden="true">{{ initial }}</span>
    <span class="author-chip-name">{{ label }}</span>
  </router-link>
  <span
    v-else-if="label"
    class="author-chip"
    :class="size === 'sm' ? 'author-chip-sm' : 'author-chip-md'"
  >
    <span class="author-chip-avatar" aria-hidden="true">{{ initial }}</span>
    <span class="author-chip-name">{{ label }}</span>
  </span>
</template>
