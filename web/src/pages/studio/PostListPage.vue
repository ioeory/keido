<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Plus, Trash2, Pencil, ExternalLink } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Post } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import VisibilityBadge from '@/components/VisibilityBadge.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import PostQuickEditModal from '@/components/PostQuickEditModal.vue'
import { deleteConfirmKey, postStatusLabelKey, postTypeLabelKey } from '@/lib/postLabels'

const { t } = useI18n()
const posts = ref<Post[]>([])
const loading = ref(true)
const quickEditId = ref<number | null>(null)
const quickEditOpen = ref(false)

async function load() {
  loading.value = true
  try {
    posts.value = await api.getList<Post>('/author/posts')
  } finally {
    loading.value = false
  }
}

async function remove(post: Post) {
  if (!confirm(t(deleteConfirmKey(post.type)))) return
  await api.del(`/author/posts/${post.id}`)
  posts.value = posts.value.filter((p) => p.id !== post.id)
}

function openQuickEdit(post: Post) {
  quickEditId.value = post.id
  quickEditOpen.value = true
}

function postLabel(post: Post) {
  if (post.type === 'meme') {
    const text = post.body?.trim()
    if (text) return text.length > 48 ? `${text.slice(0, 48)}…` : text
    if (post.cover_image) return t('post.memeWithImage')
    return t('post.meme')
  }
  return post.title || post.slug
}

function onQuickSaved() {
  void load()
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader :title="t('studio.posts')">
      <template #actions>
        <RouterLink to="/studio/posts/new" class="no-underline">
          <Button>
            <Plus class="h-4 w-4" aria-hidden="true" />
            {{ t('post.newPost') }}
          </Button>
        </RouterLink>
      </template>
    </PageHeader>

    <LoadingSkeleton v-if="loading" :lines="3" />
    <EmptyState v-else-if="posts.length === 0" :message="t('post.noPosts')" />
    <div v-else class="keido-table-wrap">
      <table class="keido-table">
        <thead>
          <tr>
            <th>{{ t('post.title') }}</th>
            <th>{{ t('post.type') }}</th>
            <th>{{ t('post.status') }}</th>
            <th>{{ t('post.visibility') }}</th>
            <th>{{ t('post.date') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="post in posts" :key="post.id">
            <td>
              <div class="flex flex-col gap-0.5">
                <button
                  type="button"
                  class="text-left font-medium text-accent underline-offset-2 hover:underline"
                  @click="openQuickEdit(post)"
                >
                  {{ postLabel(post) }}
                </button>
                <span v-if="post.type !== 'meme'" class="text-xs text-muted">{{ post.slug }}</span>
              </div>
            </td>
            <td><Badge>{{ t(postTypeLabelKey(post.type)) }}</Badge></td>
            <td>
              <Badge :variant="post.status === 'published' ? 'success' : 'warning'">
                {{ t(postStatusLabelKey(post.status)) }}
              </Badge>
            </td>
            <td><VisibilityBadge :visibility="post.visibility" /></td>
            <td class="text-muted">{{ new Date(post.created_at).toLocaleDateString() }}</td>
            <td>
              <div class="flex items-center justify-end gap-0.5">
                <Button
                  variant="ghost"
                  size="sm"
                  :aria-label="t('post.quickEdit')"
                  @click="openQuickEdit(post)"
                >
                  <Pencil class="h-4 w-4 text-accent" />
                </Button>
                <RouterLink
                  v-if="post.status === 'published'"
                  :to="`/p/${post.slug}`"
                  class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-md text-muted hover:text-foreground"
                  :aria-label="t('post.viewPublic')"
                  target="_blank"
                >
                  <ExternalLink class="h-4 w-4" />
                </RouterLink>
                <Button variant="ghost" size="sm" :aria-label="t('post.delete')" @click="remove(post)">
                  <Trash2 class="h-4 w-4 text-danger" />
                </Button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <PostQuickEditModal
      :open="quickEditOpen"
      :post-id="quickEditId"
      @close="quickEditOpen = false"
      @saved="onQuickSaved"
    />
  </div>
</template>
