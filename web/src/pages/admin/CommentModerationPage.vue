<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Check, Trash2 } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Comment } from '@/types'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'

const comments = ref<Comment[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    comments.value = await api.get<Comment[]>('/admin/comments?status=pending')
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
    <h1 class="mb-6 font-heading text-4xl">Comment moderation</h1>

    <div v-if="loading" class="py-12 text-center text-muted">Loading…</div>
    <div v-else-if="comments.length === 0" class="py-12 text-center text-muted">No pending comments.</div>
    <div v-else class="space-y-3">
      <Card v-for="comment in comments" :key="comment.id" padding="md">
        <div class="mb-2 flex items-center justify-between text-sm">
          <strong>{{ comment.author_name }}</strong>
          <time class="text-muted">{{ new Date(comment.created_at).toLocaleDateString() }}</time>
        </div>
        <p class="mb-3 text-sm">{{ comment.body }}</p>
        <div class="flex gap-2">
          <Button variant="primary" size="sm" @click="approve(comment.id)">
            <Check class="h-4 w-4" aria-hidden="true" />
            Approve
          </Button>
          <Button variant="danger" size="sm" @click="remove(comment.id)">
            <Trash2 class="h-4 w-4" aria-hidden="true" />
            Delete
          </Button>
        </div>
      </Card>
    </div>
  </div>
</template>
