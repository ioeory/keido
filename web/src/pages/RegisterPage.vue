<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { ApiError } from '@/types'
import { validatePassword, passwordStrength } from '@/lib/password'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import AuthShell from '@/components/ui/AuthShell.vue'
import Badge from '@/components/ui/Badge.vue'

const route = useRoute()
const auth = useAuthStore()
const { t } = useI18n()

const username = ref('')
const password = ref('')
const displayName = ref('')
const inviteCode = ref('')
const error = ref('')
const loading = ref(false)

const strength = computed(() => passwordStrength(password.value))
const strengthLabel = computed(() => {
  if (!password.value) return ''
  const key = { weak: 'auth.passwordWeak', fair: 'auth.passwordFair', strong: 'auth.passwordStrong' }[strength.value]
  return t(key)
})

onMounted(() => {
  const invite = route.query.invite
  if (typeof invite === 'string') inviteCode.value = invite
})

async function submit() {
  const check = validatePassword(password.value)
  if (!check.ok) {
    error.value = t('auth.passwordRules')
    return
  }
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
    error.value = e instanceof ApiError ? e.message : t('auth.registerFailed')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AuthShell>
    <h1 class="mb-2 text-center font-heading text-4xl">{{ t('auth.register') }}</h1>
    <p v-if="inviteCode" class="mb-4 text-center">
      <Badge variant="accent">Invite: {{ inviteCode }}</Badge>
    </p>
    <form class="space-y-4" @submit.prevent="submit">
      <Input v-model="username" :label="t('auth.username')" autocomplete="username" />
      <Input v-model="displayName" :label="t('auth.displayName')" />
      <Input v-model="password" type="password" :label="t('auth.password')" autocomplete="new-password" :hint="t('auth.passwordRules')" />
      <p
        v-if="password"
        class="text-xs"
        :class="{
          'text-danger': strength === 'weak',
          'text-muted': strength === 'fair',
          'text-success': strength === 'strong',
        }"
      >
        {{ strengthLabel }}
      </p>
      <Input v-model="inviteCode" :label="t('auth.inviteCode')" placeholder="inv_…" />
      <p v-if="error" class="text-sm text-danger">{{ error }}</p>
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? t('auth.creating') : t('auth.createAccount') }}
      </Button>
    </form>
    <p class="mt-4 text-center text-sm text-muted">
      {{ t('auth.haveAccount') }}
      <RouterLink to="/login" class="text-accent underline">{{ t('auth.login') }}</RouterLink>
    </p>
  </AuthShell>
</template>
