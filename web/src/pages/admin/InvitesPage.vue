<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus, Copy, Trash2, Link } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Invite } from '@/types'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'

const invites = ref<Invite[]>([])
const creating = ref(false)
const copied = ref<string | null>(null)

async function load() {
  invites.value = await api.get<Invite[]>('/admin/invites')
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
  if (!confirm('Delete unused invite?')) return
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
    <div class="mb-6 flex items-center justify-between">
      <h1 class="font-heading text-4xl">Invites</h1>
      <Button :disabled="creating" @click="create">
        <Plus class="h-4 w-4" aria-hidden="true" />
        {{ creating ? 'Creating…' : 'Create invite' }}
      </Button>
    </div>

    <div v-if="invites.length === 0" class="py-12 text-center text-muted">No invites yet.</div>
    <div v-else class="space-y-3">
      <Card v-for="invite in invites" :key="invite.id" padding="md">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <code class="text-sm">{{ invite.code }}</code>
            <div class="mt-1 flex flex-wrap gap-2 text-xs text-muted">
              <span>Expires {{ new Date(invite.expires_at).toLocaleDateString() }}</span>
              <Badge v-if="invite.used_at" variant="success">Used</Badge>
              <Badge v-else variant="muted">Available</Badge>
            </div>
          </div>
          <div class="flex gap-2">
            <Button v-if="!invite.used_at" variant="secondary" size="sm" @click="copyLink(invite.code)">
              <Copy class="h-4 w-4" aria-hidden="true" />
              {{ copied === invite.code ? 'Copied' : 'Copy link' }}
            </Button>
            <Button
              v-if="!invite.used_at"
              variant="ghost"
              size="sm"
              aria-label="Delete"
              @click="remove(invite.id)"
            >
              <Trash2 class="h-4 w-4 text-danger" />
            </Button>
          </div>
        </div>
        <p v-if="!invite.used_at" class="mt-2 flex items-center gap-1 text-xs text-muted">
          <Link class="h-3 w-3" aria-hidden="true" />
          {{ inviteLink(invite.code) }}
        </p>
      </Card>
    </div>
  </div>
</template>
