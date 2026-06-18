<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Upload, Copy, Trash2, ImageIcon } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { MediaItem } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { mediaUrl } from '@/lib/mediaUrl'

const { t } = useI18n()
const files = ref<MediaItem[]>([])
const uploading = ref(false)
const copied = ref<number | null>(null)

async function load() {
  files.value = await api.getList<MediaItem>('/author/media')
}

async function upload(e: Event) {
  const input = e.target as HTMLInputElement
  if (!input.files?.length) return
  uploading.value = true
  try {
    await api.upload(input.files[0], 'author')
    await load()
  } finally {
    uploading.value = false
    input.value = ''
  }
}

async function remove(id: number) {
  await api.del(`/author/media/${id}`)
  await load()
}

async function copyUrl(id: number, url: string) {
  await navigator.clipboard.writeText(mediaUrl(url))
  copied.value = id
  setTimeout(() => { copied.value = null }, 2000)
}

function isImageUrl(url: string) {
  return /\.(png|jpe?g|gif|webp|svg|avif)(\?|$)/i.test(url)
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader :title="t('studio.mediaLibrary')" />

    <label class="upload-zone mb-6">
      <Upload class="h-4 w-4 text-accent" aria-hidden="true" />
      {{ uploading ? t('studio.uploading') : t('studio.uploadImage') }}
      <input type="file" accept="image/*" class="hidden" @change="upload" />
    </label>

    <EmptyState v-if="files.length === 0" :message="t('studio.noMedia')" :icon="ImageIcon" />
    <div v-else class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
      <Card v-for="file in files" :key="file.id" padding="sm" glow hover>
        <div class="keido-media-frame mb-2 overflow-hidden">
          <img
            v-if="file.mime_type?.startsWith('image/') || isImageUrl(file.url)"
            :src="mediaUrl(file.url)"
            alt=""
            class="h-32 w-full object-cover"
            loading="lazy"
          />
          <p v-else class="truncate p-2 text-xs text-muted">{{ file.mime_type }}</p>
        </div>
        <div class="flex gap-1">
          <Button variant="secondary" size="sm" @click="copyUrl(file.id, file.url)">
            <Copy class="h-3 w-3" aria-hidden="true" />
            {{ copied === file.id ? t('studio.copied') : t('studio.copy') }}
          </Button>
          <Button variant="ghost" size="sm" :aria-label="t('common.delete')" @click="remove(file.id)">
            <Trash2 class="h-3 w-3 text-danger" />
          </Button>
        </div>
      </Card>
    </div>
  </div>
</template>
