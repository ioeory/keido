<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'

const props = defineProps<{
  channel: '' | 'article' | 'meme'
  total: number
  loading?: boolean
}>()

const app = useAppStore()
const { t } = useI18n()

const isHome = computed(() => props.channel === '')

const headline = computed(() => {
  if (props.channel === 'article') return t('feed.articles')
  if (props.channel === 'meme') return t('feed.memes')
  return app.siteName
})

const hint = computed(() => {
  if (props.channel === 'article') return t('feed.articlesHint')
  if (props.channel === 'meme') return t('feed.memesHint')
  return app.siteTagline || t('feed.allHint')
})

const streams = [
  { to: '/', channel: '' as const, labelKey: 'feed.title' },
  { to: '/articles', channel: 'article' as const, labelKey: 'feed.articles' },
  { to: '/memes', channel: 'meme' as const, labelKey: 'feed.memes' },
]

function streamActive(channel: '' | 'article' | 'meme') {
  return props.channel === channel
}
</script>

<template>
  <header class="feed-hero" :class="{ 'feed-hero-home': isHome }">
    <div class="feed-hero-top">
      <p class="feed-hero-prompt" aria-hidden="true">
        <span class="feed-hero-prompt-sign">$</span>
        keido feed
        <span class="feed-hero-prompt-args">--public</span>
        <span v-if="channel" class="feed-hero-prompt-args"> --type={{ channel }}</span>
      </p>
      <div v-if="$slots.actions" class="feed-hero-actions">
        <slot name="actions" />
      </div>
    </div>

    <div class="feed-hero-body">
      <div class="feed-hero-copy">
        <h1 class="feed-hero-title">{{ headline }}</h1>
        <p class="feed-hero-hint">{{ hint }}</p>
      </div>
      <dl v-if="!loading && total > 0" class="feed-hero-stats">
        <div class="feed-hero-stat">
          <dt>{{ t('feed.statTotal') }}</dt>
          <dd>{{ total }}</dd>
        </div>
      </dl>
    </div>

    <nav class="feed-stream-nav" :aria-label="t('feed.streamNav')">
      <RouterLink
        v-for="stream in streams"
        :key="stream.to"
        :to="stream.to"
        class="feed-stream-tab"
        :class="{ 'feed-stream-tab-active': streamActive(stream.channel) }"
        :aria-current="streamActive(stream.channel) ? 'page' : undefined"
      >
        {{ t(stream.labelKey) }}
      </RouterLink>
    </nav>
  </header>
</template>
