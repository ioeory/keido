<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, Copy, Trash2, Link } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Invite } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import EmptyState from '@/components/ui/EmptyState.vue'

const { t } = useI18n()
const invites = ref<Invite[]>([])
const creating = ref(false)
const copied = ref<string | null>(null)

async function load() {
  invites.value = await api.getList<Invite>('/admin/invites')
}

async function create() {
  creating.value = true
  try {
    await api.post('/admin/invites')
    await load()
  } finally {
    creating.value = false
  }
}

async function remove(id: number) {
  if (!confirm(t('admin.deleteInviteConfirm'))) return
  await api.del(`/admin/invites/${id}`)
  await load()
}

function inviteLink(code: string) {
  return `${window.location.origin}/register?invite=${encodeURIComponent(code)}`
}

async function copyLink(code: string) {
  await navigator.clipboard.writeText(inviteLink(code))
  copied.value = code
  setTimeout(() => { copied.value = null }, 2000)
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader :title="t('admin.invites')">
      <template #actions>
        <Button :disabled="creating" @click="create">
          <Plus class="h-4 w-4" aria-hidden="true" />
          {{ creating ? t('admin.creating') : t('admin.createInvite') }}
        </Button>
      </template>
    </PageHeader>

    <EmptyState v-if="invites.length === 0" :message="t('admin.noInvites')" :icon="Link" />
    <div v-else class="space-y-3">
      <Card v-for="invite in invites" :key="invite.id" padding="md" glow>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <code class="rounded bg-background px-2 py-1 text-sm">{{ invite.code }}</code>
            <div class="mt-1 flex flex-wrap gap-2 text-xs text-muted">
              <span>{{ t('admin.expires') }} {{ new Date(invite.expires_at).toLocaleDateString() }}</span>
              <Badge v-if="invite.used_at" variant="success">{{ t('admin.used') }}</Badge>
              <Badge v-else variant="muted">{{ t('admin.available') }}</Badge>
            </div>
          </div>
          <div class="flex gap-2">
            <Button v-if="!invite.used_at" variant="secondary" size="sm" @click="copyLink(invite.code)">
              <Copy class="h-4 w-4" aria-hidden="true" />
              {{ copied === invite.code ? t('studio.copied') : t('admin.copyLink') }}
            </Button>
            <Button
              v-if="!invite.used_at"
              variant="ghost"
              size="sm"
              :aria-label="t('common.delete')"
              @click="remove(invite.id)"
            >
              <Trash2 class="h-4 w-4 text-danger" />
            </Button>
          </div>
        </div>
        <p v-if="!invite.used_at" class="mt-2 flex items-center gap-1 break-all text-xs text-muted">
          <Link class="h-3 w-3 shrink-0" aria-hidden="true" />
          {{ inviteLink(invite.code) }}
        </p>
      </Card>
    </div>
  </div>
</template>
