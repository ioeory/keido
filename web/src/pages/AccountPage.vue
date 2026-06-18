<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  User,
  Shield,
  PenLine,
  LayoutDashboard,
  Mail,
  MessageSquare,
  Users,
  Settings,
  FileText,
  Kanban,
  Image,
  Info,
  RefreshCw,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/lib/api'
import { ApiError } from '@/types'
import { validatePassword } from '@/lib/password'
import Card from '@/components/ui/Card.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import ThemePicker from '@/components/ThemePicker.vue'

const auth = useAuthStore()
const { t } = useI18n()

type IMIntegration = {
  provider: string
  enabled: boolean
  config: Record<string, string>
  webhook_url?: string
  has_webhook_secret?: boolean
}

type TaskSync = {
  provider: string
  display_name: string
  enabled: boolean
  config: Record<string, string>
  connected: boolean
  last_sync_at?: string
}

const telegram = ref<IMIntegration | null>(null)
const telegramToken = ref('')
const telegramChatId = ref('')
const telegramSecret = ref('')
const telegramEnabled = ref(false)
const taskSyncs = ref<TaskSync[]>([])
const savingIM = ref(false)
const savingSync = ref<string | null>(null)
const syncMsg = ref('')

const currentPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const changingPassword = ref(false)
const passwordMsg = ref('')
const passwordError = ref('')

const roleLabel = computed(() => {
  switch (auth.role) {
    case 'admin':
      return t('role.admin')
    case 'author':
      return t('role.author')
    default:
      return t('role.member')
  }
})

async function loadIntegrations() {
  if (!auth.isLoggedIn) return
  try {
    const im = await api.getList<IMIntegration>('/me/integrations/im')
    const tg = im.find((x) => x.provider === 'telegram')
    if (tg) {
      telegram.value = tg
      telegramEnabled.value = tg.enabled
      telegramChatId.value = tg.config.chat_id || ''
      telegramToken.value = tg.config.bot_token || ''
      telegramSecret.value = tg.has_webhook_secret ? '••••••••' : ''
    }
    taskSyncs.value = await api.getList<TaskSync>('/me/integrations/task-sync')
  } catch {
    /* ignore */
  }
}

async function saveTelegram() {
  savingIM.value = true
  try {
    const res = await api.put<{ webhook_url?: string }>('/me/integrations/im/telegram', {
      enabled: telegramEnabled.value,
      config: {
        bot_token: telegramToken.value,
        chat_id: telegramChatId.value,
      },
      webhook_secret: telegramSecret.value === '••••••••' ? '' : telegramSecret.value,
    })
    if (res.webhook_url) {
      telegram.value = {
        ...telegram.value!,
        webhook_url: res.webhook_url,
        provider: 'telegram',
        enabled: telegramEnabled.value,
        config: {},
      }
    }
    syncMsg.value = t('account.saved')
  } finally {
    savingIM.value = false
    setTimeout(() => { syncMsg.value = '' }, 2000)
  }
}

async function saveTaskSync(item: TaskSync) {
  savingSync.value = item.provider
  try {
    await api.put(`/me/integrations/task-sync/${item.provider}`, {
      enabled: item.enabled,
      config: item.config,
    })
    syncMsg.value = t('account.saved')
  } finally {
    savingSync.value = null
    setTimeout(() => { syncMsg.value = '' }, 2000)
  }
}

async function runSync(provider: string) {
  savingSync.value = provider
  try {
    await api.post(`/me/integrations/task-sync/${provider}/sync`)
    await loadIntegrations()
    syncMsg.value = t('account.saved')
  } catch (e) {
    syncMsg.value = e instanceof ApiError ? e.message : t('account.syncFailed')
  } finally {
    savingSync.value = null
  }
}

async function changePassword() {
  passwordError.value = ''
  passwordMsg.value = ''
  const check = validatePassword(newPassword.value)
  if (!check.ok) {
    passwordError.value = t('auth.passwordRules')
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    passwordError.value = t('auth.passwordMismatch')
    return
  }
  changingPassword.value = true
  try {
    await api.post('/auth/change-password', {
      current_password: currentPassword.value,
      new_password: newPassword.value,
    })
    passwordMsg.value = t('auth.passwordUpdated')
    currentPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    await auth.logout()
  } catch (e) {
    passwordError.value = e instanceof ApiError ? e.message : t('common.error')
  } finally {
    changingPassword.value = false
  }
}

onMounted(loadIntegrations)

const adminLinks = [
  { to: '/admin', labelKey: 'account.adminDashboard', icon: LayoutDashboard },
  { to: '/admin/invites', labelKey: 'account.invites', icon: Mail },
  { to: '/admin/comments', labelKey: 'account.comments', icon: MessageSquare },
  { to: '/admin/users', labelKey: 'account.users', icon: Users },
  { to: '/admin/settings', labelKey: 'account.settings', icon: Settings },
]

const studioLinks = [
  { to: '/studio', labelKey: 'account.studioDashboard', icon: LayoutDashboard },
  { to: '/studio/posts', labelKey: 'account.posts', icon: FileText },
  { to: '/studio/tasks', labelKey: 'account.tasks', icon: Kanban },
  { to: '/studio/media', labelKey: 'account.media', icon: Image },
]
</script>

<template>
  <div class="mx-auto max-w-2xl space-y-6">
    <PageHeader :title="t('account.title')" />

    <Card padding="md" glow class="space-y-4">
      <div class="flex items-center gap-4">
        <div class="flex h-14 w-14 items-center justify-center rounded-full bg-accent-soft">
          <User class="h-7 w-7 text-accent" aria-hidden="true" />
        </div>
        <div>
          <p class="font-heading text-2xl">{{ auth.user?.display_name || auth.user?.username }}</p>
          <p class="text-sm text-muted">@{{ auth.user?.username }}</p>
        </div>
      </div>
      <div class="flex items-center gap-2">
        <Badge>{{ roleLabel }}</Badge>
        <Shield v-if="auth.isAdmin" class="h-4 w-4 text-accent" aria-hidden="true" />
        <PenLine v-else-if="auth.isAuthor" class="h-4 w-4 text-accent" aria-hidden="true" />
      </div>
    </Card>

    <Card padding="md" glow class="space-y-4">
      <h2 class="font-heading text-xl">{{ t('auth.changePassword') }}</h2>
      <p class="text-sm text-muted">{{ t('auth.changePasswordHint') }}</p>
      <Input v-model="currentPassword" type="password" :label="t('auth.currentPassword')" autocomplete="current-password" />
      <Input v-model="newPassword" type="password" :label="t('auth.newPassword')" autocomplete="new-password" :hint="t('auth.passwordRules')" />
      <Input v-model="confirmPassword" type="password" :label="t('auth.confirmPassword')" autocomplete="new-password" />
      <p v-if="passwordError" class="text-sm text-danger">{{ passwordError }}</p>
      <p v-if="passwordMsg" class="text-sm text-success">{{ passwordMsg }}</p>
      <Button :disabled="changingPassword" @click="changePassword">
        {{ changingPassword ? t('auth.updatingPassword') : t('auth.changePassword') }}
      </Button>
    </Card>

    <Card v-if="auth.isAdmin" padding="md" glow class="space-y-3">
      <h2 class="font-heading text-xl">{{ t('account.administration') }}</h2>
      <div class="grid gap-2">
        <RouterLink
          v-for="link in adminLinks"
          :key="link.to"
          :to="link.to"
          class="panel-link w-full"
        >
          <component :is="link.icon" class="h-4 w-4 text-accent" aria-hidden="true" />
          {{ t(link.labelKey) }}
        </RouterLink>
      </div>
    </Card>

    <Card v-if="auth.isAuthor" padding="md" glow class="space-y-3">
      <h2 class="font-heading text-xl">{{ t('account.studio') }}</h2>
      <div class="grid gap-2">
        <RouterLink
          v-for="link in studioLinks"
          :key="link.to"
          :to="link.to"
          class="panel-link w-full"
        >
          <component :is="link.icon" class="h-4 w-4 text-accent" aria-hidden="true" />
          {{ t(link.labelKey) }}
        </RouterLink>
      </div>
    </Card>

    <Card v-if="auth.role === 'member'" padding="md" glow class="space-y-3">
      <div class="flex items-start gap-2">
        <Info class="mt-0.5 h-4 w-4 shrink-0 text-accent" aria-hidden="true" />
        <div class="space-y-2 text-sm text-muted">
          <p>{{ t('account.memberHint1') }}</p>
          <p>{{ t('account.memberHint2') }}</p>
          <p>{{ t('account.memberHint3') }}</p>
        </div>
      </div>
    </Card>

    <Card padding="md" glow class="space-y-4">
      <h2 class="font-heading text-xl">{{ t('account.appearance') }}</h2>
      <ThemePicker />
    </Card>

    <Card v-if="auth.isAuthor" padding="md" glow class="space-y-4">
      <h2 class="font-heading text-xl">{{ t('account.integrations') }}</h2>
      <p v-if="syncMsg" class="text-sm text-accent">{{ syncMsg }}</p>

      <div class="space-y-3 rounded-md border border-border p-3">
        <h3 class="font-medium">{{ t('account.telegram') }}</h3>
        <p class="text-xs text-muted">{{ t('account.telegramHint') }}</p>
        <label class="flex items-center gap-2 text-sm">
          <input v-model="telegramEnabled" type="checkbox" class="h-4 w-4" />
          {{ t('account.enableTelegram') }}
        </label>
        <Input v-model="telegramToken" :label="t('account.botToken')" type="password" autocomplete="off" />
        <Input v-model="telegramChatId" :label="t('account.chatId')" />
        <Input v-model="telegramSecret" :label="t('account.webhookSecret')" type="password" autocomplete="off" />
        <p v-if="telegram?.webhook_url" class="break-all text-xs text-muted">
          {{ t('account.webhookUrl') }}: {{ telegram.webhook_url }}
        </p>
        <Button size="sm" :disabled="savingIM" @click="saveTelegram">{{ t('account.save') }}</Button>
      </div>

      <div class="space-y-3">
        <h3 class="font-medium">{{ t('account.taskSync') }}</h3>
        <p class="text-xs text-muted">{{ t('account.taskSyncHint') }}</p>
        <div
          v-for="item in taskSyncs"
          :key="item.provider"
          class="space-y-2 rounded-md border border-border p-3"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-medium">{{ item.display_name }}</span>
            <Badge v-if="item.connected" variant="success">{{ t('account.connected') }}</Badge>
          </div>
          <label class="flex items-center gap-2 text-sm">
            <input v-model="item.enabled" type="checkbox" class="h-4 w-4" />
            {{ t('account.enable') }}
          </label>
          <Input
            v-model="item.config.access_token"
            :label="t('account.accessToken')"
            type="password"
            autocomplete="off"
            :placeholder="t('account.accessTokenPlaceholder')"
          />
          <div class="flex gap-2">
            <Button size="sm" :disabled="savingSync === item.provider" @click="saveTaskSync(item)">
              {{ t('account.save') }}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              :disabled="savingSync === item.provider"
              @click="runSync(item.provider)"
            >
              <RefreshCw class="h-4 w-4" aria-hidden="true" />
              {{ t('account.syncNow') }}
            </Button>
          </div>
        </div>
      </div>
    </Card>

    <Button variant="danger" @click="auth.logout()">{{ t('account.signOut') }}</Button>
  </div>
</template>
