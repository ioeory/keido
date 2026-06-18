<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ImageIcon, Upload, X } from 'lucide-vue-next'
import { clipboardImageFile, uploadAuthorImage } from '@/lib/upload'
import { mediaUrl } from '@/lib/mediaUrl'
import Button from '@/components/ui/Button.vue'

const model = defineModel<string>({ default: '' })

const props = withDefaults(
  defineProps<{
    /** Use meme-friendly copy instead of article cover labels */
    mode?: 'cover' | 'meme'
  }>(),
  { mode: 'cover' },
)

const { t } = useI18n()
const uploading = ref(false)
const error = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
const dropActive = ref(false)

async function applyFile(file: File) {
  uploading.value = true
  error.value = ''
  try {
    model.value = await uploadAuthorImage(file)
  } catch {
    error.value = t('post.coverUploadFailed')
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

async function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  await applyFile(file)
  input.value = ''
}

function onDrop(e: DragEvent) {
  dropActive.value = false
  const file = e.dataTransfer?.files?.[0]
  if (!file?.type.startsWith('image/')) return
  e.preventDefault()
  void applyFile(file)
}

function clearCover() {
  model.value = ''
}

const labelKey = computed(() => (props.mode === 'meme' ? 'post.memeImage' : 'post.coverImage'))
const pasteHintKey = computed(() => (props.mode === 'meme' ? 'post.memePasteHint' : 'post.coverPasteHint'))
const dropHintKey = computed(() => (props.mode === 'meme' ? 'post.memeDropHint' : 'post.coverDropHint'))
const urlPlaceholderKey = computed(() => (props.mode === 'meme' ? 'post.memeUrlPlaceholder' : 'post.coverUrlPlaceholder'))
const uploadKey = computed(() => (props.mode === 'meme' ? 'post.uploadMeme' : 'post.uploadCover'))
const removeKey = computed(() => (props.mode === 'meme' ? 'post.removeMeme' : 'post.removeCover'))
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label class="text-sm font-medium text-muted">{{ t(labelKey) }}</label>
    <p class="text-xs text-muted">{{ t(pasteHintKey) }}</p>

    <div
      class="cover-dropzone"
      :class="{
        'cover-dropzone-active': dropActive,
        'cover-dropzone-has': !!model,
        'cover-dropzone-meme': mode === 'meme',
      }"
      tabindex="0"
      @paste="onPaste"
      @dragover.prevent="dropActive = true"
      @dragleave.prevent="dropActive = false"
      @drop.prevent="onDrop"
    >
      <div v-if="model" class="cover-preview">
        <img
          :src="mediaUrl(model)"
          alt=""
          class="cover-preview-img"
          :class="{ 'cover-preview-img-meme': mode === 'meme' }"
        />
        <Button type="button" variant="ghost" size="sm" class="cover-clear" :aria-label="t(removeKey)" @click="clearCover">
          <X class="h-4 w-4" />
        </Button>
      </div>
      <div v-else class="cover-placeholder">
        <ImageIcon class="h-8 w-8 text-muted/50" aria-hidden="true" />
        <span class="text-sm text-muted">{{ t(dropHintKey) }}</span>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <input
        v-model="model"
        type="text"
        class="keido-select min-h-11 flex-1"
        :placeholder="t(urlPlaceholderKey)"
      />
      <Button type="button" variant="secondary" size="sm" :disabled="uploading" @click="fileInput?.click()">
        <Upload class="h-4 w-4" aria-hidden="true" />
        {{ uploading ? t('studio.uploading') : t(uploadKey) }}
      </Button>
      <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="onFileChange" />
    </div>

    <p v-if="uploading" class="text-xs text-accent">{{ t('studio.uploadingImage') }}</p>
    <p v-if="error" class="text-sm text-danger">{{ error }}</p>
  </div>
</template>

<style scoped>
.cover-dropzone {
  position: relative;
  min-height: 9rem;
  border-radius: var(--radius-md);
  border: 2px dashed var(--keido-border);
  background: var(--keido-background);
  outline: none;
  transition:
    border-color var(--motion-fast, 150ms) ease,
    background-color var(--motion-fast, 150ms) ease;
}

.cover-dropzone:focus-visible {
  border-color: var(--keido-accent);
  box-shadow: 0 0 0 2px var(--keido-accent-soft);
}

.cover-dropzone-active {
  border-color: var(--keido-accent);
  background: var(--keido-accent-soft);
}

.cover-dropzone-has {
  border-style: solid;
}

.cover-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  min-height: 9rem;
  padding: 1rem;
  text-align: center;
}

.cover-preview {
  position: relative;
  overflow: hidden;
  border-radius: calc(var(--radius-md) - 2px);
}

.cover-preview-img {
  display: block;
  width: 100%;
  max-height: 12rem;
  object-fit: cover;
}

.cover-preview-img-meme {
  max-height: 20rem;
  object-fit: contain;
}

.cover-dropzone-meme {
  min-height: 12rem;
}

.cover-clear {
  position: absolute;
  top: 0.5rem;
  right: 0.5rem;
  background: var(--keido-surface) !important;
  border: 1px solid var(--keido-border);
}
</style>
