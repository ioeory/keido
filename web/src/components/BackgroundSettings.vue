<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ImageIcon, Upload, X } from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import {
  THEME_BG_OVERLAY_DEFAULT,
  THEME_BG_OVERLAY_MAX,
  THEME_BG_OVERLAY_MIN,
  type ThemeBackgroundConfig,
} from '@/lib/themeBackground'
import { clipboardImageFile, uploadAuthorImage } from '@/lib/upload'
import { mediaUrl } from '@/lib/mediaUrl'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'

const app = useAppStore()
const { t } = useI18n()

const urlDraft = ref(app.themeBackground?.imageUrl ?? '')
const uploading = ref(false)
const error = ref('')
const fileInput = ref<HTMLInputElement | null>(null)

watch(
  () => app.themeBackground?.imageUrl,
  (value) => {
    urlDraft.value = value ?? ''
  },
)

const backgroundEnabled = computed({
  get: () => app.themeBackground?.enabled ?? false,
  set: (enabled: boolean) => {
    const imageUrl = app.themeBackground?.imageUrl ?? urlDraft.value.trim()
    if (!imageUrl) return
    commit({
      enabled,
      imageUrl,
      overlayOpacity: app.themeBackground?.overlayOpacity ?? THEME_BG_OVERLAY_DEFAULT,
    })
  },
})

const overlayPercent = computed({
  get: () =>
    Math.round((app.themeBackground?.overlayOpacity ?? THEME_BG_OVERLAY_DEFAULT) * 100),
  set: (pct: number) => {
    const clamped = Math.min(100, Math.max(0, pct))
    const imageUrl = app.themeBackground?.imageUrl ?? urlDraft.value.trim()
    if (!imageUrl) return
    commit({
      enabled: app.themeBackground?.enabled ?? false,
      imageUrl,
      overlayOpacity: clamped / 100,
    })
  },
})

const previewUrl = computed(() => {
  const raw = app.themeBackground?.imageUrl || urlDraft.value.trim()
  return raw ? mediaUrl(raw) : ''
})

const hasImage = computed(() => Boolean(app.themeBackground?.imageUrl || urlDraft.value.trim()))
const isActive = computed(() => Boolean(app.themeBackground?.enabled && app.themeBackground?.imageUrl))

function commit(config: ThemeBackgroundConfig | null) {
  if (!config?.imageUrl.trim()) {
    app.setThemeBackground(null)
    return
  }
  app.setThemeBackground({
    enabled: config.enabled,
    imageUrl: config.imageUrl.trim(),
    overlayOpacity: config.overlayOpacity,
  })
}

function applyUrl() {
  error.value = ''
  const imageUrl = urlDraft.value.trim()
  if (!imageUrl) {
    commit(null)
    return
  }
  commit({
    enabled: app.themeBackground?.enabled ?? true,
    imageUrl,
    overlayOpacity: app.themeBackground?.overlayOpacity ?? THEME_BG_OVERLAY_DEFAULT,
  })
}

async function applyFile(file: File) {
  uploading.value = true
  error.value = ''
  try {
    const imageUrl = await uploadAuthorImage(file)
    urlDraft.value = imageUrl
    commit({
      enabled: true,
      imageUrl,
      overlayOpacity: app.themeBackground?.overlayOpacity ?? THEME_BG_OVERLAY_DEFAULT,
    })
  } catch {
    error.value = t('theme.backgroundUploadFailed')
  } finally {
    uploading.value = false
  }
}

async function onPaste(e: ClipboardEvent) {
  const file = clipboardImageFile(e)
  if (!file) return
  e.preventDefault()
  await applyFile(file)
}

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  void applyFile(file)
  input.value = ''
}

function clearBackground() {
  urlDraft.value = ''
  error.value = ''
  commit(null)
}
</script>

<template>
  <div class="appearance-bg-settings" @paste="onPaste">
    <label class="appearance-option appearance-bg-enable">
      <input
        v-model="backgroundEnabled"
        type="checkbox"
        class="appearance-checkbox"
        :disabled="!hasImage"
      />
      <span>{{ t('theme.backgroundEnable') }}</span>
    </label>
    <p class="appearance-bg-lead">{{ t('theme.backgroundHint') }}</p>

    <div
      v-if="previewUrl"
      class="appearance-bg-preview"
      :class="{ 'appearance-bg-preview-inactive': !isActive }"
      :style="{
        backgroundImage: `url(${previewUrl})`,
        '--preview-overlay': app.themeBackground?.overlayOpacity ?? THEME_BG_OVERLAY_DEFAULT,
      }"
    >
      <span class="appearance-bg-preview-label">
        {{ isActive ? t('theme.backgroundPreview') : t('theme.backgroundPreviewOff') }}
      </span>
    </div>

    <div class="appearance-bg-fields">
      <Input
        v-model="urlDraft"
        type="url"
        :placeholder="t('theme.backgroundUrlPlaceholder')"
        @keydown.enter.prevent="applyUrl"
        @blur="applyUrl"
      />

      <div class="appearance-bg-actions">
        <input
          ref="fileInput"
          type="file"
          accept="image/*"
          class="sr-only"
          @change="onFileChange"
        />
        <Button
          type="button"
          variant="secondary"
          size="sm"
          :disabled="uploading"
          @click="fileInput?.click()"
        >
          <Upload class="h-4 w-4" aria-hidden="true" />
          {{ uploading ? t('theme.backgroundUploading') : t('theme.backgroundUpload') }}
        </Button>
        <Button
          v-if="hasImage"
          type="button"
          variant="ghost"
          size="sm"
          @click="clearBackground"
        >
          <X class="h-4 w-4" aria-hidden="true" />
          {{ t('theme.backgroundClear') }}
        </Button>
      </div>

      <p v-if="error" class="appearance-bg-error">{{ error }}</p>
      <p v-else class="appearance-bg-note">
        <ImageIcon class="inline h-3.5 w-3.5 align-text-bottom" aria-hidden="true" />
        {{ t('theme.backgroundPasteHint') }}
      </p>
    </div>

    <label class="appearance-bg-overlay">
      <span class="appearance-bg-overlay-head">
        <span>{{ t('theme.backgroundOverlay') }}</span>
        <span class="appearance-bg-overlay-value">{{ overlayPercent }}%</span>
      </span>
      <input
        v-model.number="overlayPercent"
        type="range"
        class="appearance-bg-slider"
        :min="Math.round(THEME_BG_OVERLAY_MIN * 100)"
        :max="Math.round(THEME_BG_OVERLAY_MAX * 100)"
        :disabled="!hasImage"
      />
      <span class="appearance-bg-overlay-hint">{{ t('theme.backgroundOverlayHint') }}</span>
    </label>
  </div>
</template>
