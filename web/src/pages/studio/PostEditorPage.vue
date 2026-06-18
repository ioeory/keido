<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api } from '@/lib/api'
import { formatTagsInput, parseTagsInput } from '@/lib/tags'
import type { Post } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import FormSelect from '@/components/ui/FormSelect.vue'
import Card from '@/components/ui/Card.vue'
import MarkdownEditor from '@/components/MarkdownEditor.vue'
import CoverImageField from '@/components/CoverImageField.vue'
import { clipboardImageFile, uploadAuthorImage } from '@/lib/upload'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const isEdit = computed(() => !!route.params.id)
const isMeme = computed(() => form.value.type === 'meme')

const form = ref({
  title: '',
  slug: '',
  type: 'article' as 'article' | 'meme',
  body: '',
  excerpt: '',
  cover_image: '',
  tagsInput: '',
  status: 'draft' as 'draft' | 'published',
  visibility: 'public' as 'public' | 'password' | 'login',
  password: '',
})

const saving = ref(false)
const uploading = ref(false)
const error = ref('')

const pageTitle = computed(() => {
  if (isMeme.value) {
    return isEdit.value ? t('post.editMeme') : t('post.newMeme')
  }
  return isEdit.value ? t('post.editPost') : t('post.newPost')
})

onMounted(async () => {
  if (!isEdit.value) {
    const q = route.query.type
    if (q === 'article' || q === 'meme') {
      form.value.type = q
    }
  }
  if (isEdit.value) {
    try {
      const post = await api.get<Post>(`/author/posts/${route.params.id}`)
      form.value = {
        title: post.title,
        slug: post.slug,
        type: post.type,
        body: post.body || '',
        excerpt: post.excerpt || '',
        cover_image: post.cover_image || '',
        tagsInput: formatTagsInput(post.tags),
        status: (post.status as 'draft' | 'published') || 'draft',
        visibility: (post.visibility as 'public' | 'password' | 'login') || 'public',
        password: '',
      }
    } catch {
      error.value = t('post.loadFailed')
    }
  }
})

function genSlug() {
  if (!isEdit.value && form.value.type === 'article') {
    form.value.slug = form.value.title
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
  }
}

watch(() => form.value.title, genSlug)

async function onMemePaste(e: ClipboardEvent) {
  const file = clipboardImageFile(e)
  if (!file) return
  e.preventDefault()
  uploading.value = true
  error.value = ''
  try {
    form.value.cover_image = await uploadAuthorImage(file)
  } catch {
    error.value = t('post.coverUploadFailed')
  } finally {
    uploading.value = false
  }
}

async function save() {
  if (isMeme.value && !form.value.cover_image && !form.value.body.trim()) {
    error.value = t('post.memeContentRequired')
    return
  }

  saving.value = true
  error.value = ''
  try {
    const payload = isMeme.value
      ? {
          title: '',
          slug: form.value.slug,
          type: 'meme' as const,
          body: form.value.body.trim(),
          excerpt: '',
          cover_image: form.value.cover_image,
          tags: parseTagsInput(form.value.tagsInput),
          status: form.value.status,
          visibility: form.value.visibility,
          password: form.value.password || undefined,
        }
      : {
          title: form.value.title,
          slug: form.value.slug,
          type: form.value.type,
          body: form.value.body,
          excerpt: form.value.excerpt,
          cover_image: form.value.cover_image,
          tags: parseTagsInput(form.value.tagsInput),
          status: form.value.status,
          visibility: form.value.visibility,
          password: form.value.password || undefined,
        }

    if (isEdit.value) {
      await api.put(`/author/posts/${route.params.id}`, payload)
    } else {
      await api.post('/author/posts', payload)
    }
    router.push('/studio/posts')
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('post.saveFailed')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <PageHeader :title="pageTitle" />

    <Card padding="lg" glow :class="isMeme ? 'max-w-xl' : 'max-w-4xl'">
      <form class="space-y-4" @submit.prevent="save" @paste="isMeme ? onMemePaste($event) : undefined">
        <template v-if="isMeme">
          <p class="text-sm text-muted">{{ t('post.memeEditorHint') }}</p>
          <CoverImageField v-model="form.cover_image" mode="meme" />
          <div class="flex flex-col gap-1.5">
            <label for="meme-caption" class="text-sm font-medium text-muted">{{ t('post.memeCaption') }}</label>
            <textarea
              id="meme-caption"
              v-model="form.body"
              rows="3"
              maxlength="500"
              class="rounded-md border border-border bg-background px-3 py-2 text-sm"
              :placeholder="t('post.memeCaptionPlaceholder')"
            />
          </div>
          <Input v-model="form.tagsInput" :label="t('studio.tags')" :placeholder="t('studio.tagsHint')" />
        </template>

        <template v-else>
          <Input v-model="form.title" :label="t('post.title')" />
          <Input v-model="form.slug" :label="t('post.slug')" />
          <FormSelect id="post-type" v-model="form.type" :label="t('post.type')">
            <option value="article">{{ t('post.article') }}</option>
            <option value="meme">{{ t('post.meme') }}</option>
          </FormSelect>
          <div class="flex flex-col gap-1.5">
            <label class="text-sm font-medium text-muted">{{ t('post.body') }}</label>
            <MarkdownEditor v-model="form.body" />
          </div>
          <Input v-model="form.excerpt" :label="t('post.excerpt')" />
          <CoverImageField v-model="form.cover_image" />
          <Input v-model="form.tagsInput" :label="t('studio.tags')" :placeholder="t('studio.tagsHint')" />
        </template>

        <FormSelect id="post-status" v-model="form.status" :label="t('post.status')">
          <option value="draft">{{ t('post.draft') }}</option>
          <option value="published">{{ t('post.published') }}</option>
        </FormSelect>
        <FormSelect id="post-visibility" v-model="form.visibility" :label="t('post.visibility')">
          <option value="public">{{ t('post.public') }}</option>
          <option value="password">{{ t('post.passwordProtected') }}</option>
          <option value="login">{{ t('post.loginRequired') }}</option>
        </FormSelect>
        <Input
          v-if="form.visibility === 'password'"
          v-model="form.password"
          type="password"
          :label="t('post.postPassword')"
        />

        <p v-if="error" class="text-sm text-danger">{{ error }}</p>
        <Button type="submit" :disabled="saving">
          {{ saving ? t('post.saving') : (isMeme ? t('post.saveMeme') : t('post.savePost')) }}
        </Button>
      </form>
    </Card>
  </div>
</template>
