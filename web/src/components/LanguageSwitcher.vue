<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import type { Locale } from '@/i18n'
import Button from '@/components/ui/Button.vue'

const app = useAppStore()
const { t } = useI18n()

const locales: { id: Locale; label: string }[] = [
  { id: 'zh', label: '中文' },
  { id: 'en', label: 'EN' },
]

function pick(loc: Locale) {
  app.setLocale(loc)
}
</script>

<template>
  <div
    class="inline-flex items-center rounded-md border border-border bg-surface p-0.5"
    role="group"
    :aria-label="t('account.language')"
  >
    <Button
      v-for="loc in locales"
      :key="loc.id"
      :variant="app.locale === loc.id ? 'primary' : 'ghost'"
      size="sm"
      class="min-w-11 px-2"
      :aria-pressed="app.locale === loc.id"
      @click="pick(loc.id)"
    >
      {{ loc.label }}
    </Button>
  </div>
</template>
