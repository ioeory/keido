<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RotateCcw } from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import {
  TOKEN_FIELDS,
  cloneCustomTheme,
  presetDefaults,
  tokensForMode,
  type CustomThemeConfig,
  type PresetThemeStyle,
} from '@/lib/themeCustom'
import { resolvePreviewMode } from '@/lib/themes'
import Button from '@/components/ui/Button.vue'

const app = useAppStore()
const { t } = useI18n()

const editMode = ref<'light' | 'dark'>(resolvePreviewMode(app.themeMode))

const draft = ref<CustomThemeConfig>(
  app.themeCustom
    ? cloneCustomTheme(app.themeCustom)
    : presetDefaults(app.themeStyle === 'custom' ? 'terminal' : (app.themeStyle as PresetThemeStyle)),
)

watch(
  () => app.themeCustom,
  (cfg) => {
    if (cfg) draft.value = cloneCustomTheme(cfg)
  },
)

watch(
  () => app.themeMode,
  () => {
    editMode.value = resolvePreviewMode(app.themeMode)
  },
)

const activeTokens = computed(() => tokensForMode(draft.value, editMode.value))
const isCustom = computed(() => app.themeStyle === 'custom')

function ensureCustom() {
  if (app.themeStyle !== 'custom') {
    const base = app.themeStyle as PresetThemeStyle
    draft.value = presetDefaults(base)
  }
}

function onTokenChange(key: keyof typeof activeTokens.value, value: string) {
  ensureCustom()
  draft.value[editMode.value][key] = value
  app.setThemeCustom(cloneCustomTheme(draft.value))
}

function onOptionChange(field: 'cursorBlink' | 'monoFont', value: boolean) {
  ensureCustom()
  draft.value[field] = value
  app.setThemeCustom(cloneCustomTheme(draft.value))
}

function resetToBase() {
  draft.value = presetDefaults(draft.value.baseStyle)
  app.setThemeCustom(null)
  app.setThemeStyle(draft.value.baseStyle)
}

function startFromCurrentPreset() {
  const base: PresetThemeStyle =
    app.themeStyle === 'custom'
      ? (app.themeCustom?.baseStyle ?? 'terminal')
      : (app.themeStyle as PresetThemeStyle)
  draft.value = presetDefaults(base)
  app.setThemeCustom(cloneCustomTheme(draft.value))
}

function setBaseStyle(style: PresetThemeStyle) {
  draft.value = presetDefaults(style)
  if (app.themeStyle === 'custom') {
    app.setThemeCustom(cloneCustomTheme(draft.value))
  }
}

function presetLabelKey(style: PresetThemeStyle) {
  return style === 'tokyo-night' ? 'theme.tokyoNight' : `theme.${style}`
}
</script>

<template>
  <div class="appearance-customizer">
    <div v-if="!isCustom" class="appearance-customizer-start">
      <p class="appearance-customizer-lead">{{ t('theme.customizeHint') }}</p>
      <Button type="button" variant="secondary" size="sm" @click="startFromCurrentPreset">
        {{ t('theme.startCustomize') }}
      </Button>
    </div>

    <template v-else>
      <div class="appearance-customizer-toolbar">
        <div class="appearance-mode-rail appearance-mode-rail-compact" role="group" :aria-label="t('account.themeMode')">
          <button
            type="button"
            class="appearance-mode-btn appearance-mode-btn-compact"
            :class="{ 'appearance-mode-btn-active': editMode === 'light' }"
            @click="editMode = 'light'"
          >
            {{ t('theme.light') }}
          </button>
          <button
            type="button"
            class="appearance-mode-btn appearance-mode-btn-compact"
            :class="{ 'appearance-mode-btn-active': editMode === 'dark' }"
            @click="editMode = 'dark'"
          >
            {{ t('theme.dark') }}
          </button>
        </div>

        <div class="appearance-customizer-actions">
          <Button type="button" variant="ghost" size="sm" @click="resetToBase">
            <RotateCcw class="h-4 w-4" aria-hidden="true" />
            {{ t('theme.resetToPreset', { name: t(presetLabelKey(draft.baseStyle)) }) }}
          </Button>
        </div>
      </div>

      <div class="appearance-token-grid">
        <label
          v-for="field in TOKEN_FIELDS"
          :key="field.key"
          class="appearance-token-row"
        >
          <input
            type="color"
            class="appearance-color-input"
            :value="activeTokens[field.key]"
            @input="onTokenChange(field.key, ($event.target as HTMLInputElement).value)"
          />
          <span class="appearance-token-label">{{ t(field.labelKey) }}</span>
          <code class="appearance-token-hex">{{ activeTokens[field.key] }}</code>
        </label>
      </div>

      <div class="appearance-option-row">
        <label class="appearance-option">
          <input
            :checked="draft.cursorBlink"
            type="checkbox"
            class="appearance-checkbox"
            @change="onOptionChange('cursorBlink', ($event.target as HTMLInputElement).checked)"
          />
          {{ t('theme.cursorBlink') }}
        </label>
        <label class="appearance-option">
          <input
            :checked="draft.monoFont"
            type="checkbox"
            class="appearance-checkbox"
            @change="onOptionChange('monoFont', ($event.target as HTMLInputElement).checked)"
          />
          {{ t('theme.monoFont') }}
        </label>
      </div>

      <div class="appearance-base-preset">
        <span>{{ t('theme.basePreset') }}</span>
        <select
          class="keido-select appearance-base-select"
          :value="draft.baseStyle"
          @change="setBaseStyle(($event.target as HTMLSelectElement).value as PresetThemeStyle)"
        >
          <option value="terminal">{{ t('theme.terminal') }}</option>
          <option value="classic">{{ t('theme.classic') }}</option>
          <option value="ocean">{{ t('theme.ocean') }}</option>
          <option value="tokyo-night">{{ t('theme.tokyoNight') }}</option>
        </select>
      </div>
    </template>
  </div>
</template>
