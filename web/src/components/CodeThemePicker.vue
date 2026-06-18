<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import type { CodeTheme } from '@/lib/codeThemes'
import {
  CODE_THEME_DEFINITIONS,
  getCodeThemeDef,
} from '@/lib/codeThemes'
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

const selectedLabel = computed(() => t(getCodeThemeDef(app.codeTheme).labelKey))

function selectTheme(id: CodeTheme) {
  app.setCodeTheme(id)
}

function previewColors(id: CodeTheme) {
  return getCodeThemeDef(id).preview[previewMode.value]
}
</script>

<template>
  <div class="code-theme-picker space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-sm font-medium text-muted">{{ t('account.codeTheme') }}</p>
      <p class="text-sm text-muted">{{ t('codeTheme.selected', { name: selectedLabel }) }}</p>
    </div>

    <div
      class="grid grid-cols-1 gap-3 sm:grid-cols-2"
      role="listbox"
      :aria-label="t('account.codeTheme')"
    >
      <button
        v-for="def in CODE_THEME_DEFINITIONS"
        :key="def.id"
        type="button"
        role="option"
        :aria-selected="app.codeTheme === def.id"
        class="code-theme-card"
        :class="{ 'code-theme-card-selected': app.codeTheme === def.id }"
        @click="selectTheme(def.id)"
      >
        <div class="code-theme-card-header">
          <span class="code-theme-card-name">{{ t(def.labelKey) }}</span>
          <Check
            v-if="app.codeTheme === def.id"
            class="h-4 w-4 shrink-0 text-accent"
            aria-hidden="true"
          />
        </div>

        <div
          class="code-theme-preview"
          :style="{ backgroundColor: previewColors(def.id).bg }"
        >
          <div class="code-theme-line">
            <span class="code-theme-muted">const</span>
            <span :style="{ color: previewColors(def.id).func }"> greet</span>
            <span class="code-theme-muted"> = () =&gt; </span>
            <span :style="{ color: previewColors(def.id).string }">"Hello"</span>
          </div>
          <div class="code-theme-line">
            <span :style="{ color: previewColors(def.id).keyword }">return</span>
            <span :style="{ color: previewColors(def.id).func }"> greet</span>
            <span class="code-theme-muted">()</span>
          </div>
          <div class="code-theme-line">
            <span :style="{ color: previewColors(def.id).comment }">// {{ t(def.descKey) }}</span>
          </div>
        </div>
      </button>
    </div>
  </div>
</template>

<style scoped>
.code-theme-card {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  width: 100%;
  padding: 0.75rem;
  border-radius: var(--radius-lg);
  border: 2px solid var(--keido-border);
  background: var(--keido-surface);
  text-align: left;
  cursor: pointer;
  transition:
    border-color var(--motion-fast, 150ms) ease,
    box-shadow var(--motion-fast, 150ms) ease;
}

.code-theme-card:hover {
  border-color: var(--keido-accent);
}

.code-theme-card-selected {
  border-color: var(--keido-accent);
  box-shadow: 0 0 0 1px var(--keido-accent);
}

.code-theme-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.code-theme-card-name {
  font-size: 0.875rem;
  font-weight: 600;
}

.code-theme-preview {
  border-radius: var(--radius-md);
  padding: 0.625rem 0.75rem;
  font-family: ui-monospace, monospace;
  font-size: 0.6875rem;
  line-height: 1.5;
  overflow: hidden;
}

.code-theme-line {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.code-theme-muted {
  color: var(--keido-muted);
}

.code-theme-card-selected .code-theme-preview {
  outline: 1px solid var(--keido-border);
}
</style>
