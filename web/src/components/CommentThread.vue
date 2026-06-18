<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { MessageCircle, Reply } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Comment } from '@/types'
import CommentForm from '@/components/CommentForm.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'

const props = defineProps<{ postId: number }>()

const comments = ref<Comment[]>([])
const replyTo = ref<number | null>(null)
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    comments.value = await api.get<Comment[]>(`/comments?post_id=${props.postId}`)
  } finally {
    loading.value = false
  }
}

function startReply(id: number) {
  replyTo.value = id
}

function cancelReply() {
  replyTo.value = null
}

onMounted(load)
</script>

<template>
  <section class="mt-10 space-y-6">
    <h3 class="flex items-center gap-2 font-heading text-2xl">
      <MessageCircle class="h-6 w-6 text-accent" aria-hidden="true" />
      Comments
    </h3>

    <div v-if="loading" class="text-center text-muted">Loading comments…</div>
    <div v-else-if="comments.length === 0" class="text-center text-muted">No comments yet.</div>

    <div v-for="comment in comments" :key="comment.id" class="space-y-3">
      <Card padding="sm">
        <div class="mb-2 flex items-center justify-between text-sm">
          <strong>{{ comment.author_name }}</strong>
          <time class="text-muted">{{ new Date(comment.created_at).toLocaleDateString() }}</time>
        </div>
        <p class="text-sm leading-relaxed">{{ comment.body }}</p>
        <Button variant="ghost" size="sm" class="mt-2" @click="startReply(comment.id)">
          <Reply class="h-4 w-4" aria-hidden="true" />
          Reply
        </Button>
      </Card>

      <div v-for="child in comment.children" :key="child.id" class="ml-8">
        <Card padding="sm" class="bg-background">
          <div class="mb-2 flex items-center justify-between text-sm">
            <strong>{{ child.author_name }}</strong>
            <time class="text-muted">{{ new Date(child.created_at).toLocaleDateString() }}</time>
          </div>
          <p class="text-sm leading-relaxed">{{ child.body }}</p>
        </Card>
      </div>
    </div>

    <Card padding="md">
      <p v-if="replyTo" class="mb-3 text-sm text-muted">
        Replying to comment #{{ replyTo }} —
        <button type="button" class="text-accent underline" @click="cancelReply">cancel</button>
      </p>
      <CommentForm
        :post-id="postId"
        :parent-id="replyTo"
        @submitted="load(); cancelReply()"
      />
    </Card>
  </section>
</template>
