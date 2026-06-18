<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/lib/api'
import { useAppStore } from '@/stores/app'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import FormSelect from '@/components/ui/FormSelect.vue'
import Card from '@/components/ui/Card.vue'

const app = useAppStore()
const { t } = useI18n()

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
    message.value = t('admin.settingsSaved')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <PageHeader :title="t('admin.settings')" />

    <Card padding="md" glow class="max-w-lg space-y-4">
      <Input v-model="settings.site_name" :label="t('admin.siteName')" />
      <Input v-model="settings.site_tagline" :label="t('admin.siteTagline')" />

      <FormSelect id="allow-open" v-model="settings.allow_open_register" :label="t('admin.allowOpenRegister')">
        <option value="true">{{ t('admin.allowOpenYes') }}</option>
        <option value="false">{{ t('admin.allowOpenNo') }}</option>
      </FormSelect>

      <FormSelect id="guest-mod" v-model="settings.guest_comment_moderation" :label="t('admin.guestModeration')">
        <option value="true">{{ t('admin.guestModYes') }}</option>
        <option value="false">{{ t('admin.guestModNo') }}</option>
      </FormSelect>

      <p v-if="message" class="text-sm text-success">{{ message }}</p>
      <Button :disabled="saving" @click="save">
        {{ saving ? t('admin.saving') : t('admin.saveSettings') }}
      </Button>
    </Card>
  </div>
</template>
