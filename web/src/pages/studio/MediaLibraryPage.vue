<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Upload, Copy, Trash2 } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { MediaItem } from '@/types'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'

const files = ref<MediaItem[]>([])
const uploading = ref(false)
const copied = ref<number | null>(null)

async function load() {
  files.value = await api.get<MediaItem[]>('/author/media')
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
  await navigator.clipboard.writeText(url)
  copied.value = id
  setTimeout(() => { copied.value = null }, 2000)
}

onMounted(load)
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">Media library</h1>

    <label class="mb-6 inline-flex cursor-pointer items-center gap-2 rounded-md bg-primary px-4 py-2 text-sm text-background">
      <Upload class="h-4 w-4" aria-hidden="true" />
      {{ uploading ? 'Uploading…' : 'Upload image' }}
      <input type="file" accept="image/*" class="hidden" @change="upload" />
    </label>

    <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
      <Card v-for="file in files" :key="file.id" padding="sm">
        <img
          v-if="file.mime_type?.startsWith('image/')"
          :src="file.url"
          alt=""
          class="mb-2 h-32 w-full rounded object-cover"
        />
        <p v-else class="mb-2 truncate text-xs text-muted">{{ file.mime_type }}</p>
        <div class="flex gap-1">
          <Button variant="secondary" size="sm" @click="copyUrl(file.id, file.url)">
            <Copy class="h-3 w-3" aria-hidden="true" />
            {{ copied === file.id ? 'Copied' : 'Copy' }}
          </Button>
          <Button variant="ghost" size="sm" aria-label="Delete" @click="remove(file.id)">
            <Trash2 class="h-3 w-3 text-danger" />
          </Button>
        </div>
      </Card>
    </div>
  </div>
</template>
