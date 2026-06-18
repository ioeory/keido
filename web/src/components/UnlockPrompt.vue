<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Lock, LogIn } from 'lucide-vue-next'
import { api } from '@/lib/api'
import { ApiError } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import AuthShell from '@/components/ui/AuthShell.vue'

const props = defineProps<{
  slug: string
  visibility?: string
}>()

const emit = defineEmits<{ unlocked: [] }>()
const { t } = useI18n()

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
    error.value = e instanceof ApiError ? e.message : t('unlock.failed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AuthShell>
    <Lock v-if="visibility !== 'login'" class="mx-auto mb-4 h-10 w-10 text-accent" aria-hidden="true" />
    <LogIn v-else class="mx-auto mb-4 h-10 w-10 text-accent" aria-hidden="true" />

    <h2 class="text-center font-heading text-3xl">
      {{ visibility === 'login' ? t('unlock.membersOnly') : t('unlock.passwordRequired') }}
    </h2>
    <p class="mt-2 text-center text-sm text-muted">
      {{ visibility === 'login' ? t('unlock.loginHint') : t('unlock.passwordHint') }}
    </p>

    <form v-if="visibility !== 'login'" class="mt-6 space-y-4 text-left" @submit.prevent="unlock">
      <Input
        v-model="password"
        type="password"
        :label="t('unlock.password')"
        :placeholder="t('unlock.passwordPlaceholder')"
        :error="error"
      />
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? t('unlock.unlocking') : t('unlock.unlock') }}
      </Button>
    </form>

    <div v-else class="mt-6">
      <RouterLink to="/login" class="block no-underline">
        <Button class="w-full">{{ t('unlock.logIn') }}</Button>
      </RouterLink>
    </div>
  </AuthShell>
</template>
