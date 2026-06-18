<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { FileText, ImageIcon, Plus } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import Button from '@/components/ui/Button.vue'

const props = withDefaults(
  defineProps<{
    /** Highlight article or meme on filtered feed pages */
    context?: '' | 'article' | 'meme'
    /** Stack vertically for empty state */
    layout?: 'inline' | 'stacked'
  }>(),
  {
    context: '',
    layout: 'inline',
  },
)

const auth = useAuthStore()
const { t } = useI18n()

const show = computed(() => auth.isAuthor)

function btnVariant(type: 'article' | 'meme') {
  if (!props.context) return type === 'article' ? 'primary' : 'secondary'
  return props.context === type ? 'primary' : 'secondary'
}
</script>

<template>
  <div
    v-if="show"
    class="quick-create"
    :class="layout === 'stacked' ? 'quick-create-stacked' : 'quick-create-inline'"
    :aria-label="t('feed.quickCreate')"
  >
    <RouterLink to="/studio/posts/new?type=article" class="no-underline">
      <Button :variant="btnVariant('article')" size="sm">
        <FileText class="h-4 w-4" aria-hidden="true" />
        {{ t('feed.newArticle') }}
      </Button>
    </RouterLink>
    <RouterLink to="/studio/posts/new?type=meme" class="no-underline">
      <Button :variant="btnVariant('meme')" size="sm">
        <ImageIcon class="h-4 w-4" aria-hidden="true" />
        {{ t('feed.newMeme') }}
      </Button>
    </RouterLink>
    <RouterLink v-if="layout === 'stacked'" to="/studio/posts" class="quick-create-all no-underline">
      <Plus class="h-4 w-4" aria-hidden="true" />
      {{ t('feed.managePosts') }}
    </RouterLink>
  </div>
</template>

<style scoped>
.quick-create-inline {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.quick-create-stacked {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.625rem;
  margin-top: 1rem;
}

.quick-create-all {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  margin-top: 0.25rem;
  font-size: 0.8125rem;
  color: var(--keido-muted);
  transition: color var(--motion-fast, 150ms) ease;
}

.quick-create-all:hover {
  color: var(--keido-accent);
}
</style>
