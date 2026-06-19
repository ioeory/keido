<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import type { CodeTheme } from '@/lib/codeThemes'
import { CODE_THEME_DEFINITIONS, getCodeThemeDef } from '@/lib/codeThemes'
import { resolvePreviewMode } from '@/lib/themes'

const app = useAppStore()
const { t } = useI18n()

const previewMode = ref(resolvePreviewMode(app.themeMode))

function syncPreviewMode() {
  previewMode.value = resolvePreviewMode(app.themeMode)
}

let media: MediaQueryList | null = null

onMounted(() => {
  media = window.matchMedia('(prefers-color-scheme: dark)')
  media.addEventListener('change', syncPreviewMode)
})

onUnmounted(() => {
  media?.removeEventListener('change', syncPreviewMode)
})

function selectTheme(id: CodeTheme) {
  app.setCodeTheme(id)
}

function previewColors(id: CodeTheme) {
  return getCodeThemeDef(id).preview[previewMode.value]
}
</script>

<template>
  <div
    class="appearance-syntax-rail"
    role="listbox"
    :aria-label="t('account.codeTheme')"
  >
    <button
      v-for="def in CODE_THEME_DEFINITIONS"
      :key="def.id"
      type="button"
      role="option"
      :aria-selected="app.codeTheme === def.id"
      class="appearance-syntax-card"
      :class="{ 'appearance-syntax-card-active': app.codeTheme === def.id }"
      @click="selectTheme(def.id)"
    >
      <div class="appearance-syntax-head">
        <span class="appearance-syntax-name">{{ t(def.labelKey) }}</span>
        <Check
          v-if="app.codeTheme === def.id"
          class="h-3.5 w-3.5 shrink-0 text-accent"
          aria-hidden="true"
        />
      </div>

      <div
        class="appearance-syntax-preview"
        :style="{ backgroundColor: previewColors(def.id).bg }"
      >
        <p class="appearance-syntax-line">
          <span class="appearance-syntax-muted">const</span>
          <span :style="{ color: previewColors(def.id).func }"> x</span>
          <span class="appearance-syntax-muted"> = </span>
          <span :style="{ color: previewColors(def.id).string }">"hi"</span>
        </p>
        <p class="appearance-syntax-line">
          <span :style="{ color: previewColors(def.id).keyword }">return</span>
          <span class="appearance-syntax-muted"> x</span>
        </p>
      </div>
    </button>
  </div>
</template>
