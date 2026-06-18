<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '@/lib/api'
import { useAppStore } from '@/stores/app'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Card from '@/components/ui/Card.vue'

const app = useAppStore()

const settings = ref({
  site_name: '',
  site_tagline: '',
  allow_open_register: 'true',
  guest_comment_moderation: 'true',
})

const saving = ref(false)
const message = ref('')

onMounted(async () => {
  const data = await api.get<Record<string, string>>('/admin/settings')
  settings.value = {
    site_name: data.site_name || app.siteName,
    site_tagline: data.site_tagline || '',
    allow_open_register: data.allow_open_register ?? 'true',
    guest_comment_moderation: data.guest_comment_moderation ?? 'true',
  }
})

async function save() {
  saving.value = true
  message.value = ''
  try {
    await api.put('/admin/settings', settings.value)
    app.siteName = settings.value.site_name
    app.siteTagline = settings.value.site_tagline
    message.value = 'Settings saved'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">Settings</h1>

    <Card padding="md" class="max-w-lg space-y-4">
      <Input v-model="settings.site_name" label="Site name" />
      <Input v-model="settings.site_tagline" label="Site tagline" />

      <div class="flex flex-col gap-1.5">
        <label for="allow-open" class="text-sm font-medium text-muted">Allow open registration</label>
        <select id="allow-open" v-model="settings.allow_open_register" class="min-h-11 rounded-md border border-border bg-surface px-3 py-2">
          <option value="true">Yes — creates member accounts</option>
          <option value="false">No — invite only</option>
        </select>
      </div>

      <div class="flex flex-col gap-1.5">
        <label for="guest-mod" class="text-sm font-medium text-muted">Guest comment moderation</label>
        <select id="guest-mod" v-model="settings.guest_comment_moderation" class="min-h-11 rounded-md border border-border bg-surface px-3 py-2">
          <option value="true">Yes — guest comments need approval</option>
          <option value="false">No — auto-approve guest comments</option>
        </select>
      </div>

      <p v-if="message" class="text-sm text-success">{{ message }}</p>
      <Button :disabled="saving" @click="save">{{ saving ? 'Saving…' : 'Save settings' }}</Button>
    </Card>
  </div>
</template>
