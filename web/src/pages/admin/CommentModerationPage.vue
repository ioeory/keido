<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Trash2, MessageSquare } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Comment } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import EmptyState from '@/components/ui/EmptyState.vue'

const { t } = useI18n()
const comments = ref<Comment[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    comments.value = await api.getList<Comment>('/admin/comments?status=pending')
  } finally {
    loading.value = false
  }
}

async function approve(id: number) {
  await api.put(`/admin/comments/${id}/approve`)
  await load()
}

async function remove(id: number) {
  await api.del(`/admin/comments/${id}`)
  await load()
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader :title="t('comment.moderation')" />

    <LoadingSkeleton v-if="loading" :lines="3" />
    <EmptyState v-else-if="comments.length === 0" :message="t('comment.noPending')" :icon="MessageSquare" />
    <div v-else class="space-y-3">
      <Card v-for="comment in comments" :key="comment.id" padding="md" glow accent>
        <div class="mb-2 flex items-center justify-between text-sm">
          <strong>{{ comment.author_name }}</strong>
          <time class="text-muted">{{ new Date(comment.created_at).toLocaleDateString() }}</time>
        </div>
        <p class="mb-3 text-sm">{{ comment.body }}</p>
        <div class="flex gap-2">
          <Button variant="primary" size="sm" @click="approve(comment.id)">
            <Check class="h-4 w-4" aria-hidden="true" />
            {{ t('comment.approve') }}
          </Button>
          <Button variant="danger" size="sm" @click="remove(comment.id)">
            <Trash2 class="h-4 w-4" aria-hidden="true" />
            {{ t('common.delete') }}
          </Button>
        </div>
      </Card>
    </div>
  </div>
</template>
