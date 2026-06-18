<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ExternalLink } from 'lucide-vue-next'
import { api } from '@/lib/api'
import { formatTagsInput, parseTagsInput } from '@/lib/tags'
import type { Post } from '@/types'
import Modal from '@/components/ui/Modal.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import FormSelect from '@/components/ui/FormSelect.vue'
import CoverImageField from '@/components/CoverImageField.vue'

const props = defineProps<{
  open: boolean
  postId: number | null
}>()

const emit = defineEmits<{
  close: []
  saved: []
}>()

const { t } = useI18n()
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const slug = ref('')
const form = ref({
  title: '',
  excerpt: '',
  cover_image: '',
  status: 'draft' as 'draft' | 'published',
  visibility: 'public' as 'public' | 'password' | 'login',
  type: 'article' as 'article' | 'meme',
  body: '',
  tagsInput: '',
})

const isMeme = computed(() => form.value.type === 'meme')

watch(
  () => [props.open, props.postId] as const,
  async ([open, id]) => {
    if (!open || !id) return
    loading.value = true
    error.value = ''
    try {
      const post = await api.get<Post>(`/author/posts/${id}`)
      slug.value = post.slug
      form.value = {
        title: post.title,
        excerpt: post.excerpt || '',
        cover_image: post.cover_image || '',
        status: (post.status as 'draft' | 'published') || 'draft',
        visibility: (post.visibility as 'public' | 'password' | 'login') || 'public',
        type: post.type,
        body: post.body || '',
        tagsInput: formatTagsInput(post.tags),
      }
    } catch {
      error.value = t('post.loadFailed')
    } finally {
      loading.value = false
    }
  },
  { immediate: true },
)

async function save() {
  if (!props.postId) return
  saving.value = true
  error.value = ''
  try {
    await api.put(`/author/posts/${props.postId}`, {
      title: isMeme.value ? '' : form.value.title,
      slug: slug.value,
      type: form.value.type,
      body: form.value.body,
      excerpt: isMeme.value ? '' : form.value.excerpt,
      cover_image: form.value.cover_image,
      tags: parseTagsInput(form.value.tagsInput),
      status: form.value.status,
      visibility: form.value.visibility,
    })
    emit('saved')
    emit('close')
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('post.saveFailed')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Modal
    :open="open"
    wide
    :title="isMeme ? t('post.editMeme') : t('post.quickEdit')"
    @close="emit('close')"
  >
    <div v-if="loading" class="py-8 text-center text-muted">{{ t('common.loading') }}</div>
    <form v-else class="space-y-4" @submit.prevent="save">
      <template v-if="isMeme">
        <CoverImageField v-model="form.cover_image" mode="meme" />
        <div class="flex flex-col gap-1.5">
          <label for="quick-meme-caption" class="text-sm font-medium text-muted">{{ t('post.memeCaption') }}</label>
          <textarea
            id="quick-meme-caption"
            v-model="form.body"
            rows="3"
            maxlength="500"
            class="keido-select w-full resize-y"
            :placeholder="t('post.memeCaptionPlaceholder')"
          />
        </div>
      </template>
      <template v-else>
        <Input v-model="form.title" :label="t('post.title')" />
        <Input v-model="form.excerpt" :label="t('post.excerpt')" />
        <CoverImageField v-model="form.cover_image" />
      </template>
      <div class="grid gap-4 sm:grid-cols-2">
        <FormSelect id="quick-status" v-model="form.status" :label="t('post.status')">
          <option value="draft">{{ t('post.draft') }}</option>
          <option value="published">{{ t('post.published') }}</option>
        </FormSelect>
        <FormSelect id="quick-visibility" v-model="form.visibility" :label="t('post.visibility')">
          <option value="public">{{ t('post.public') }}</option>
          <option value="password">{{ t('post.passwordProtected') }}</option>
          <option value="login">{{ t('post.loginRequired') }}</option>
        </FormSelect>
      </div>

      <p v-if="error" class="text-sm text-danger">{{ error }}</p>

      <div class="flex flex-wrap items-center justify-between gap-2 pt-2">
        <RouterLink
          v-if="postId"
          :to="`/studio/posts/${postId}/edit`"
          class="inline-flex items-center gap-1 text-sm text-accent underline"
          @click="emit('close')"
        >
          <ExternalLink class="h-4 w-4" aria-hidden="true" />
          {{ t('post.fullEdit') }}
        </RouterLink>
        <div class="flex gap-2">
          <Button type="button" variant="secondary" @click="emit('close')">{{ t('common.cancel') }}</Button>
          <Button type="submit" :disabled="saving">{{ saving ? t('post.saving') : t('common.save') }}</Button>
        </div>
      </div>
    </form>
  </Modal>
</template>
