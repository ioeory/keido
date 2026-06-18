<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { ApiError } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Card from '@/components/ui/Card.vue'

const auth = useAuthStore()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  loading.value = true
  error.value = ''
  try {
    await auth.login(username.value, password.value)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Login failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <Card padding="lg" class="mx-auto max-w-md">
    <h1 class="mb-6 text-center font-heading text-4xl">Login</h1>
    <form class="space-y-4" @submit.prevent="submit">
      <Input v-model="username" label="Username" placeholder="Username" autocomplete="username" />
      <Input
        v-model="password"
        type="password"
        label="Password"
        placeholder="Password"
        autocomplete="current-password"
        :error="error"
        @keyup.enter="submit"
      />
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? 'Signing in…' : 'Sign in' }}
      </Button>
    </form>
    <p class="mt-4 text-center text-sm text-muted">
      No account?
      <RouterLink to="/register" class="text-accent underline">Register</RouterLink>
    </p>
  </Card>
</template>
