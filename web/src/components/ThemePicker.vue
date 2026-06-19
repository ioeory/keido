<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import {
  THEME_DEFINITIONS,
  getThemePreview,
  resolvePreviewMode,
  type ResolvedTheme,
} from '@/lib/themes'
import type { PresetThemeStyle } from '@/lib/themeCustom'

const app = useAppStore()
const { t } = useI18n()

const previewMode = ref<ResolvedTheme>(resolvePreviewMode(app.themeMode))

function syncPreviewMode() {
  previewMode.value = resolvePreviewMode(app.themeMode)
}

let media: MediaQueryList | null = null

onMounted(() => {
  media = window.matchMedia('(prefers-color-scheme: dark)')
  media.addEventListener('change', syncPreviewMode)
  syncPreviewMode()
})

onUnmounted(() => {
  media?.removeEventListener('change', syncPreviewMode)
})

const isCustomActive = computed(() => app.themeStyle === 'custom')

function selectStyle(style: PresetThemeStyle) {
  app.setThemeStyle(style)
}

function fontClass(sample: 'mono' | 'sans' | 'hand') {
  if (sample === 'mono') return 'font-mono'
  if (sample === 'hand') return 'font-heading'
  return 'font-body'
}
</script>

<template>
  <div
    class="appearance-preset-rail"
    role="listbox"
    :aria-label="t('account.themeStyle')"
  >
    <button
      v-for="def in THEME_DEFINITIONS"
      :key="def.id"
      type="button"
      role="option"
      :aria-selected="app.themeStyle === def.id"
      class="appearance-preset"
      :class="{ 'appearance-preset-active': app.themeStyle === def.id }"
      @click="selectStyle(def.id)"
    >
      <div class="appearance-preset-top">
        <span class="appearance-preset-name">{{ t(def.labelKey) }}</span>
        <Check
          v-if="app.themeStyle === def.id"
          class="h-3.5 w-3.5 shrink-0 text-accent"
          aria-hidden="true"
        />
      </div>

      <div class="appearance-preset-swatches" :aria-hidden="true">
        <span
          v-for="(color, i) in getThemePreview(def, previewMode).palette.slice(0, 5)"
          :key="i"
          class="appearance-preset-swatch"
          :style="{ backgroundColor: color }"
        />
      </div>

      <div
        class="appearance-preset-terminal"
        :class="fontClass(def.fontSample)"
        :style="{
          backgroundColor: getThemePreview(def, previewMode).background,
          borderColor: getThemePreview(def, previewMode).border,
          color: getThemePreview(def, previewMode).command,
        }"
      >
        <span :style="{ color: getThemePreview(def, previewMode).prompt }">$ </span>
        <span :style="{ color: getThemePreview(def, previewMode).string }">ok</span>
      </div>
    </button>

    <div
      class="appearance-preset appearance-preset-custom"
      :class="{ 'appearance-preset-active': isCustomActive }"
      role="note"
    >
      <div class="appearance-preset-top">
        <span class="appearance-preset-name">{{ t('theme.custom') }}</span>
        <Check
          v-if="isCustomActive"
          class="h-3.5 w-3.5 shrink-0 text-accent"
          aria-hidden="true"
        />
      </div>
      <p class="appearance-preset-custom-hint">{{ t('theme.customizeHint') }}</p>
    </div>
  </div>
</template>
