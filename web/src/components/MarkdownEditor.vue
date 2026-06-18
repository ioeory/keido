<script setup lang="ts">
import { computed } from 'vue'
import { MdEditor } from 'md-editor-v3'
import 'md-editor-v3/lib/style.css'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { resolvePreviewMode } from '@/lib/themes'
import { editorCodeTheme } from '@/lib/codeThemes'
import { api } from '@/lib/api'

const model = defineModel<string>({ required: true })

const app = useAppStore()
const { locale, t } = useI18n()

const editorTheme = computed(() =>
  resolvePreviewMode(app.themeMode) === 'dark' ? 'dark' : 'light',
)

const codeTheme = computed(() =>
  editorCodeTheme(app.codeTheme, resolvePreviewMode(app.themeMode)),
)

const editorLang = computed(() => (locale.value === 'zh' ? 'zh-CN' : 'en-US'))

async function onUploadImg(
  files: File[],
  callback: (urls: string[]) => void,
) {
  const urls: string[] = []
  for (const file of files) {
    const res = await api.upload(file, 'author')
    urls.push(res.url)
  }
  callback(urls)
}
</script>

<template>
  <div class="markdown-editor-wrap">
    <p class="mb-2 text-xs text-muted">{{ t('studio.pasteImage') }}</p>
    <MdEditor
      v-model="model"
      :theme="editorTheme"
      :code-theme="codeTheme"
      preview-theme="github"
      :language="editorLang"
      :style="{ height: '520px' }"
      :toolbars="[
        'bold', 'underline', 'italic', 'strikeThrough', '-',
        'title', 'quote', 'unorderedList', 'orderedList', 'task', '-',
        'codeRow', 'code', 'link', 'image', 'table', '-',
        'revoke', 'next', '=',
        'pageFullscreen', 'fullscreen', 'preview', 'previewOnly', 'catalog',
      ]"
      @on-upload-img="onUploadImg"
    />
  </div>
</template>

<style scoped>
.markdown-editor-wrap :deep(.md-editor) {
  border-radius: var(--radius-md);
  border-color: var(--keido-border);
  background: var(--keido-surface);
}

.markdown-editor-wrap :deep(.md-editor-dark) {
  --md-bk-color: var(--keido-surface);
  --md-border-color: var(--keido-border);
}
</style>
