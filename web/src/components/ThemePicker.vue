<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Sun, Moon, Monitor, Check } from 'lucide-vue-next'
import { useAppStore, type ThemeMode, type ThemeStyle } from '@/stores/app'
import {
  THEME_DEFINITIONS,
  getThemePreview,
  resolvePreviewMode,
  type ResolvedTheme,
} from '@/lib/themes'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import CodeThemePicker from '@/components/CodeThemePicker.vue'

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
})

onUnmounted(() => {
  media?.removeEventListener('change', syncPreviewMode)
})

const selectedLabel = computed(() => {
  const def = THEME_DEFINITIONS.find((d) => d.id === app.themeStyle)
  return def ? t(def.labelKey) : app.themeStyle
})

const modeOptions: { id: ThemeMode; icon: typeof Sun; labelKey: string }[] = [
  { id: 'light', icon: Sun, labelKey: 'theme.light' },
  { id: 'dark', icon: Moon, labelKey: 'theme.dark' },
  { id: 'system', icon: Monitor, labelKey: 'theme.system' },
]

function selectStyle(style: ThemeStyle) {
  app.setThemeStyle(style)
}

function selectMode(mode: ThemeMode) {
  app.setThemeMode(mode)
  syncPreviewMode()
}

function fontClass(sample: 'mono' | 'sans' | 'hand') {
  if (sample === 'mono') return 'font-mono'
  if (sample === 'hand') return 'font-heading'
  return 'font-body'
}
</script>

<template>
  <div class="theme-picker space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-sm text-muted">{{ t('account.themePickerHint') }}</p>
      <p class="text-sm text-muted">
        {{ t('theme.selected', { name: selectedLabel }) }}
      </p>
    </div>

    <div
      class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4"
      role="listbox"
      :aria-label="t('account.themeStyle')"
    >
      <button
        v-for="def in THEME_DEFINITIONS"
        :key="def.id"
        type="button"
        role="option"
        :aria-selected="app.themeStyle === def.id"
        class="theme-card"
        :class="{ 'theme-card-selected': app.themeStyle === def.id }"
        @click="selectStyle(def.id)"
      >
        <div class="theme-card-header">
          <span class="theme-card-name">{{ t(def.labelKey) }}</span>
          <Check
            v-if="app.themeStyle === def.id"
            class="h-4 w-4 shrink-0 text-accent"
            aria-hidden="true"
          />
        </div>

        <div
          class="theme-palette"
          :aria-hidden="true"
        >
          <span
            v-for="(color, i) in getThemePreview(def, previewMode).palette"
            :key="i"
            class="theme-swatch"
            :style="{ backgroundColor: color }"
          />
        </div>

        <div
          class="theme-preview"
          :class="fontClass(def.fontSample)"
          :style="{
            backgroundColor: getThemePreview(def, previewMode).background,
            borderColor: getThemePreview(def, previewMode).border,
            color: getThemePreview(def, previewMode).command,
          }"
        >
          <span :style="{ color: getThemePreview(def, previewMode).prompt }">$ </span>
          <span>echo </span>
          <span :style="{ color: getThemePreview(def, previewMode).string }">"Hello, world"</span>
        </div>

        <p class="theme-card-desc">{{ t(def.descKey) }}</p>
      </button>
    </div>

    <CodeThemePicker />

    <div>
      <p class="mb-2 text-sm font-medium text-muted">{{ t('account.themeMode') }}</p>
      <div class="theme-mode-segment" role="radiogroup" :aria-label="t('account.themeMode')">
        <button
          v-for="opt in modeOptions"
          :key="opt.id"
          type="button"
          role="radio"
          :aria-checked="app.themeMode === opt.id"
          class="theme-mode-btn"
          :class="{ active: app.themeMode === opt.id }"
          @click="selectMode(opt.id)"
        >
          <component :is="opt.icon" class="h-4 w-4" aria-hidden="true" />
          {{ t(opt.labelKey) }}
        </button>
      </div>
    </div>

    <div>
      <p class="mb-2 text-sm font-medium text-muted">{{ t('account.language') }}</p>
      <LanguageSwitcher />
    </div>
  </div>
</template>

<style scoped>
.theme-card {
  display: flex;
  flex-direction: column;
  gap: 0.625rem;
  width: 100%;
  padding: 0.875rem;
  border-radius: var(--radius-lg);
  border: 2px solid var(--keido-border);
  background: var(--keido-surface);
  text-align: left;
  cursor: pointer;
  transition:
    border-color var(--motion-fast, 150ms) ease,
    box-shadow var(--motion-fast, 150ms) ease,
    transform var(--motion-fast, 150ms) ease;
}

.theme-card:hover {
  border-color: var(--keido-accent);
  transform: translateY(-1px);
}

.theme-card:focus-visible {
  outline: 2px solid var(--keido-accent);
  outline-offset: 2px;
}

.theme-card-selected {
  border-color: var(--keido-accent);
  box-shadow: 0 0 0 1px var(--keido-accent), var(--shadow-md);
}

.theme-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.theme-card-name {
  font-family: var(--font-heading);
  font-size: 0.9375rem;
  font-weight: 600;
  color: var(--keido-foreground);
}

.theme-palette {
  display: flex;
  gap: 3px;
  overflow: hidden;
  border-radius: var(--radius-sm);
}

.theme-swatch {
  flex: 1;
  height: 1.125rem;
  min-width: 0;
  border-radius: 2px;
}

.theme-preview {
  padding: 0.5rem 0.625rem;
  border-radius: var(--radius-md);
  border: 1px solid;
  font-size: 0.75rem;
  line-height: 1.4;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.theme-card-desc {
  font-size: 0.6875rem;
  line-height: 1.4;
  color: var(--keido-muted);
}

.theme-mode-segment {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 0.25rem;
  padding: 0.25rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--keido-border);
  background: var(--keido-background);
}

.theme-mode-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  min-height: 2.75rem;
  padding: 0.5rem 0.875rem;
  border-radius: calc(var(--radius-md) - 2px);
  border: none;
  background: transparent;
  font-size: 0.8125rem;
  color: var(--keido-muted);
  cursor: pointer;
  transition:
    background-color var(--motion-fast, 150ms) ease,
    color var(--motion-fast, 150ms) ease;
}

.theme-mode-btn:hover {
  color: var(--keido-foreground);
  background: var(--keido-surface);
}

.theme-mode-btn.active {
  background: var(--keido-surface);
  color: var(--keido-accent);
  font-weight: 500;
  box-shadow: var(--shadow-sm);
}

.theme-mode-btn:focus-visible {
  outline: 2px solid var(--keido-accent);
  outline-offset: 1px;
}

@media (prefers-reduced-motion: reduce) {
  .theme-card:hover {
    transform: none;
  }
}
</style>
