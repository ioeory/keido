<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { ApiError } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'

const route = useRoute()
const auth = useAuthStore()

const username = ref('')
const password = ref('')
const displayName = ref('')
const inviteCode = ref('')
const error = ref('')
const loading = ref(false)

onMounted(() => {
  const invite = route.query.invite
  if (typeof invite === 'string') inviteCode.value = invite
})

async function submit() {
  loading.value = true
  error.value = ''
  try {
    await auth.register(
      username.value,
      password.value,
      displayName.value,
      inviteCode.value || undefined,
    )
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Registration failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <Card padding="lg" class="mx-auto max-w-md">
    <h1 class="mb-2 text-center font-heading text-4xl">Register</h1>
    <p v-if="inviteCode" class="mb-4 text-center">
      <Badge variant="accent">Invite: {{ inviteCode }}</Badge>
    </p>
    <form class="space-y-4" @submit.prevent="submit">
      <Input v-model="username" label="Username" placeholder="Username" autocomplete="username" />
      <Input v-model="displayName" label="Display name" placeholder="How you appear" />
      <Input
        v-model="password"
        type="password"
        label="Password"
        placeholder="Password"
        autocomplete="new-password"
      />
      <Input
        v-model="inviteCode"
        label="Invite code (optional)"
        placeholder="inv_…"
      />
      <p v-if="error" class="text-sm text-danger">{{ error }}</p>
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? 'Creating account…' : 'Create account' }}
      </Button>
    </form>
    <p class="mt-4 text-center text-sm text-muted">
      Have an account?
      <RouterLink to="/login" class="text-accent underline">Login</RouterLink>
    </p>
  </Card>
</template>
