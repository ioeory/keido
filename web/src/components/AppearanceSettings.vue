<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Sun, Moon, Monitor } from 'lucide-vue-next'
import { useAppStore, type ThemeMode } from '@/stores/app'
import {
  THEME_DEFINITIONS,
  getThemePreview,
  resolvePreviewMode,
  type ResolvedTheme,
} from '@/lib/themes'
import { tokensForMode } from '@/lib/themeCustom'
import { getCodeThemeDef } from '@/lib/codeThemes'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemePicker from '@/components/ThemePicker.vue'
import ThemeCustomizer from '@/components/ThemeCustomizer.vue'
import BackgroundSettings from '@/components/BackgroundSettings.vue'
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

const styleLabel = computed(() => {
  if (app.themeStyle === 'custom') return t('theme.custom')
  const def = THEME_DEFINITIONS.find((d) => d.id === app.themeStyle)
  return def ? t(def.labelKey) : app.themeStyle
})

const modeLabel = computed(() => {
  if (app.themeMode === 'light') return t('theme.light')
  if (app.themeMode === 'dark') return t('theme.dark')
  return t('theme.system')
})

const codeLabel = computed(() => t(getCodeThemeDef(app.codeTheme).labelKey))

const livePreview = computed(() => {
  const mode = previewMode.value
  if (app.themeStyle === 'custom' && app.themeCustom) {
    const tokens = tokensForMode(app.themeCustom, mode)
    return {
      background: tokens.background,
      surface: tokens.surface,
      border: tokens.border,
      accent: tokens.accent,
      foreground: tokens.foreground,
      muted: tokens.muted,
      accentSoft: tokens.accentSoft,
      prompt: tokens.accent,
      command: tokens.foreground,
      string: tokens.success,
    }
  }
  const presetId = app.themeStyle === 'custom' ? 'terminal' : app.themeStyle
  const def = THEME_DEFINITIONS.find((d) => d.id === presetId)!
  const colors = getThemePreview(def, mode)
  return {
    background: colors.background,
    surface: colors.surface,
    border: colors.border,
    accent: colors.prompt,
    foreground: colors.command,
    muted: colors.border,
    accentSoft: colors.surface,
    prompt: colors.prompt,
    command: colors.command,
    string: colors.string,
  }
})

const codePreview = computed(() =>
  getCodeThemeDef(app.codeTheme).preview[previewMode.value],
)

const modeOptions: { id: ThemeMode; icon: typeof Sun; labelKey: string }[] = [
  { id: 'light', icon: Sun, labelKey: 'theme.light' },
  { id: 'dark', icon: Moon, labelKey: 'theme.dark' },
  { id: 'system', icon: Monitor, labelKey: 'theme.system' },
]

function selectMode(mode: ThemeMode) {
  app.setThemeMode(mode)
  syncPreviewMode()
}
</script>

<template>
  <section class="appearance-panel" :aria-label="t('account.appearance')">
    <header class="appearance-panel-head">
      <p class="appearance-prompt" aria-hidden="true">
        <span class="appearance-prompt-sign">$</span>
        keido config
        <span class="appearance-prompt-args">--appearance</span>
      </p>
      <div class="appearance-status">
        <span class="appearance-chip">{{ styleLabel }}</span>
        <span class="appearance-chip">{{ modeLabel }}</span>
        <span class="appearance-chip appearance-chip-muted">{{ codeLabel }}</span>
      </div>
    </header>

    <p class="appearance-lead">{{ t('account.appearanceLead') }}</p>

    <div class="appearance-stage">
      <div
        class="appearance-preview"
        :aria-label="t('account.appearancePreview')"
        :style="{
          backgroundColor: livePreview.background,
          borderColor: livePreview.border,
          color: livePreview.foreground,
        }"
      >
        <div
          class="appearance-preview-chrome"
          :style="{ borderColor: livePreview.border, backgroundColor: livePreview.surface }"
        >
          <span class="appearance-preview-dot" :style="{ backgroundColor: livePreview.accent }" />
          <span class="appearance-preview-dot appearance-preview-dot-muted" />
          <span class="appearance-preview-dot appearance-preview-dot-muted" />
          <span class="appearance-preview-title" :style="{ color: livePreview.muted }">keido</span>
        </div>

        <div class="appearance-preview-body">
          <p class="appearance-preview-line font-mono text-xs">
            <span :style="{ color: livePreview.prompt }">$ </span>
            <span :style="{ color: livePreview.command }">theme apply </span>
            <span :style="{ color: livePreview.string }">"{{ styleLabel }}"</span>
          </p>

          <div
            class="appearance-preview-card"
            :style="{
              borderColor: livePreview.border,
              backgroundColor: livePreview.surface,
            }"
          >
            <span
              class="appearance-preview-badge"
              :style="{
                color: livePreview.accent,
                backgroundColor: livePreview.accentSoft,
              }"
            >
              preview
            </span>
            <p class="appearance-preview-card-title">{{ t('account.appearancePreviewTitle') }}</p>
            <p class="appearance-preview-card-body" :style="{ color: livePreview.muted }">
              {{ t('account.appearancePreviewBody') }}
            </p>
          </div>

          <div
            class="appearance-preview-code"
            :style="{ backgroundColor: codePreview.bg }"
          >
            <p class="font-mono text-[0.625rem] leading-relaxed">
              <span :style="{ color: codePreview.keyword }">const</span>
              <span :style="{ color: codePreview.func }"> theme</span>
              <span :style="{ color: livePreview.muted }"> = </span>
              <span :style="{ color: codePreview.string }">"{{ styleLabel }}"</span>
            </p>
          </div>
        </div>
      </div>

      <div class="appearance-controls">
        <div class="appearance-module">
          <div class="appearance-module-head">
            <span class="appearance-module-path">styles/presets</span>
            <span class="appearance-module-value">{{ styleLabel }}</span>
          </div>
          <ThemePicker />
        </div>

        <div class="appearance-module">
          <div class="appearance-module-head">
            <span class="appearance-module-path">display/mode</span>
            <span class="appearance-module-value">{{ modeLabel }}</span>
          </div>
          <div class="appearance-mode-rail" role="radiogroup" :aria-label="t('account.themeMode')">
            <button
              v-for="opt in modeOptions"
              :key="opt.id"
              type="button"
              role="radio"
              :aria-checked="app.themeMode === opt.id"
              class="appearance-mode-btn"
              :class="{ 'appearance-mode-btn-active': app.themeMode === opt.id }"
              @click="selectMode(opt.id)"
            >
              <component :is="opt.icon" class="h-4 w-4" aria-hidden="true" />
              {{ t(opt.labelKey) }}
            </button>
          </div>
        </div>

        <div class="appearance-module">
          <div class="appearance-module-head">
            <span class="appearance-module-path">locale</span>
          </div>
          <LanguageSwitcher />
        </div>
      </div>
    </div>

    <div class="appearance-modules">
      <div class="appearance-module appearance-module-wide">
        <div class="appearance-module-head">
          <span class="appearance-module-path">display/background</span>
        </div>
        <BackgroundSettings />
      </div>

      <div class="appearance-module appearance-module-wide">
        <div class="appearance-module-head">
          <span class="appearance-module-path">tokens/custom</span>
        </div>
        <ThemeCustomizer />
      </div>

      <div class="appearance-module appearance-module-wide">
        <div class="appearance-module-head">
          <span class="appearance-module-path">syntax/highlight</span>
          <span class="appearance-module-value">{{ codeLabel }}</span>
        </div>
        <CodeThemePicker />
      </div>
    </div>
  </section>
</template>
