<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/lib/api'
import { ApiError } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'

const props = defineProps<{ postId: number; parentId?: number | null }>()
const emit = defineEmits<{ submitted: [] }>()

const auth = useAuthStore()
const { t } = useI18n()
const body = ref('')
const name = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  if (!body.value.trim()) return
  loading.value = true
  error.value = ''
  try {
    await api.post('/comments', {
      post_id: props.postId,
      parent_id: props.parentId ?? null,
      author_name: auth.isLoggedIn ? undefined : name.value || 'Anonymous',
      body: body.value.trim(),
    })
    body.value = ''
    name.value = ''
    emit('submitted')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : t('comment.postFailed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <form class="space-y-3" @submit.prevent="submit">
    <Input
      v-if="!auth.isLoggedIn"
      v-model="name"
      :label="t('comment.yourName')"
      :placeholder="t('comment.displayName')"
    />
    <div class="flex flex-col gap-1.5">
      <label for="comment-body" class="text-sm font-medium text-muted">{{ t('comment.comment') }}</label>
      <textarea
        id="comment-body"
        v-model="body"
        rows="3"
        :placeholder="t('comment.placeholder')"
        class="min-h-24 w-full rounded-md border border-border bg-surface px-3 py-2 text-foreground placeholder:text-muted focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/20"
      />
    </div>
    <p v-if="error" class="text-sm text-danger">{{ error }}</p>
    <Button type="submit" :disabled="loading">
      {{ loading ? t('comment.posting') : t('comment.post') }}
    </Button>
  </form>
</template>
