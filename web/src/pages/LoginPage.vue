<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { ApiError } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import AuthShell from '@/components/ui/AuthShell.vue'

const auth = useAuthStore()
const { t } = useI18n()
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
    error.value = e instanceof ApiError ? e.message : t('auth.loginFailed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AuthShell>
    <h1 class="mb-6 text-center font-heading text-4xl">{{ t('auth.login') }}</h1>
    <form class="space-y-4" @submit.prevent="submit">
      <Input v-model="username" :label="t('auth.username')" autocomplete="username" />
      <Input
        v-model="password"
        type="password"
        :label="t('auth.password')"
        autocomplete="current-password"
        :error="error"
        @keyup.enter="submit"
      />
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? t('auth.signingIn') : t('auth.signIn') }}
      </Button>
    </form>
    <p class="mt-4 text-center text-sm text-muted">
      {{ t('auth.noAccount') }}
      <RouterLink to="/register" class="text-accent underline">{{ t('auth.register') }}</RouterLink>
    </p>
  </AuthShell>
</template>
