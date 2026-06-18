<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/lib/api'
import type { Post } from '@/types'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)

const form = ref({
  title: '',
  slug: '',
  type: 'article' as 'article' | 'meme',
  body: '',
  excerpt: '',
  cover_image: '',
  tags: '[]',
  status: 'draft' as 'draft' | 'published',
  visibility: 'public' as 'public' | 'password' | 'login',
  password: '',
})

const saving = ref(false)
const error = ref('')

onMounted(async () => {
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
        tags: typeof post.tags === 'string' ? post.tags : JSON.stringify(post.tags || []),
        status: (post.status as 'draft' | 'published') || 'draft',
        visibility: (post.visibility as 'public' | 'password' | 'login') || 'public',
        password: '',
      }
    } catch {
      error.value = 'Failed to load post'
    }
  }
})

function genSlug() {
  if (!isEdit.value) {
    form.value.slug = form.value.title
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
  }
}

watch(() => form.value.title, genSlug)

async function save() {
  saving.value = true
  error.value = ''
  try {
    const payload = {
      ...form.value,
      tags: JSON.parse(form.value.tags || '[]'),
      password: form.value.password || undefined,
    }
    if (isEdit.value) {
      await api.put(`/author/posts/${route.params.id}`, payload)
    } else {
      await api.post('/author/posts', payload)
    }
    router.push('/studio/posts')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Save failed'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">{{ isEdit ? 'Edit post' : 'New post' }}</h1>

    <form class="max-w-2xl space-y-4" @submit.prevent="save">
      <Input v-model="form.title" label="Title" />
      <Input v-model="form.slug" label="Slug" />
      <div class="flex flex-col gap-1.5">
        <label for="post-type" class="text-sm font-medium text-muted">Type</label>
        <select
          id="post-type"
          v-model="form.type"
          class="min-h-11 rounded-md border border-border bg-surface px-3 py-2"
        >
          <option value="article">Article</option>
          <option value="meme">Meme</option>
        </select>
      </div>
      <div class="flex flex-col gap-1.5">
        <label for="post-body" class="text-sm font-medium text-muted">Body (Markdown)</label>
        <textarea
          id="post-body"
          v-model="form.body"
          rows="15"
          class="rounded-md border border-border bg-surface px-3 py-2 font-mono text-sm"
        />
      </div>
      <Input v-model="form.excerpt" label="Excerpt" />
      <Input v-model="form.cover_image" label="Cover image URL" />
      <Input v-model="form.tags" label="Tags (JSON array)" />
      <div class="flex flex-col gap-1.5">
        <label for="post-status" class="text-sm font-medium text-muted">Status</label>
        <select id="post-status" v-model="form.status" class="min-h-11 rounded-md border border-border bg-surface px-3 py-2">
          <option value="draft">Draft</option>
          <option value="published">Published</option>
        </select>
      </div>
      <div class="flex flex-col gap-1.5">
        <label for="post-visibility" class="text-sm font-medium text-muted">Visibility</label>
        <select id="post-visibility" v-model="form.visibility" class="min-h-11 rounded-md border border-border bg-surface px-3 py-2">
          <option value="public">Public</option>
          <option value="password">Password</option>
          <option value="login">Login required</option>
        </select>
      </div>
      <Input v-if="form.visibility === 'password'" v-model="form.password" type="password" label="Password" />
      <p v-if="error" class="text-sm text-danger">{{ error }}</p>
      <Button type="submit" :disabled="saving">{{ saving ? 'Saving…' : 'Save post' }}</Button>
    </form>
  </div>
</template>
