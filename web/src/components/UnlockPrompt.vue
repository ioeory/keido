<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { Lock, LogIn } from 'lucide-vue-next'
import { api } from '@/lib/api'
import { ApiError } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Card from '@/components/ui/Card.vue'

const props = defineProps<{
  slug: string
  visibility?: string
}>()

const emit = defineEmits<{ unlocked: [] }>()

const password = ref('')
const error = ref('')
const loading = ref(false)

async function unlock() {
  loading.value = true
  error.value = ''
  try {
    await api.post(`/posts/${props.slug}/unlock`, { password: password.value })
    emit('unlocked')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Unlock failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <Card padding="lg" class="mx-auto max-w-md text-center">
    <Lock v-if="visibility !== 'login'" class="mx-auto mb-4 h-10 w-10 text-accent" aria-hidden="true" />
    <LogIn v-else class="mx-auto mb-4 h-10 w-10 text-accent" aria-hidden="true" />

    <h2 class="font-heading text-3xl">
      {{ visibility === 'login' ? 'Members Only' : 'Password Required' }}
    </h2>
    <p class="mt-2 text-sm text-muted">
      {{
        visibility === 'login'
          ? 'Please log in to view this post.'
          : 'Enter the password to unlock this post.'
      }}
    </p>

    <form v-if="visibility !== 'login'" class="mt-6 space-y-4 text-left" @submit.prevent="unlock">
      <Input v-model="password" type="password" label="Password" placeholder="Enter password" :error="error" />
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? 'Unlocking…' : 'Unlock' }}
      </Button>
    </form>

    <div v-else class="mt-6">
      <RouterLink to="/login" class="block no-underline">
        <Button class="w-full">Log in</Button>
      </RouterLink>
    </div>
  </Card>
</template>
