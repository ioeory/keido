<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Highlighter, Trash2, Pencil } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/lib/api'
import type { PostAnnotation } from '@/types'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'

const props = defineProps<{
  postId: number
  quote?: string
}>()

const emit = defineEmits<{
  'quote-used': []
}>()

const auth = useAuthStore()
const { t } = useI18n()

const items = ref<PostAnnotation[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const showForm = ref(false)
const editingId = ref<number | null>(null)
const form = ref({ quote: '', body: '' })

watch(
  () => props.quote,
  (q) => {
    if (!q || !auth.isLoggedIn) return
    form.value.quote = q
    showForm.value = true
    editingId.value = null
  },
)

async function load() {
  if (!auth.isLoggedIn) return
  loading.value = true
  try {
    items.value = await api.getList<PostAnnotation>(`/me/posts/${props.postId}/annotations`)
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.value = { quote: '', body: '' }
  editingId.value = null
  showForm.value = false
  emit('quote-used')
}

function startEdit(item: PostAnnotation) {
  editingId.value = item.id
  form.value = { quote: item.quote, body: item.body }
  showForm.value = true
}

async function save() {
  if (!form.value.body.trim()) return
  saving.value = true
  error.value = ''
  try {
    const payload = {
      quote: form.value.quote.trim(),
      body: form.value.body.trim(),
    }
    if (editingId.value) {
      await api.put(`/me/posts/${props.postId}/annotations/${editingId.value}`, payload)
    } else {
      await api.post(`/me/posts/${props.postId}/annotations`, payload)
    }
    resetForm()
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('annotation.saveFailed')
  } finally {
    saving.value = false
  }
}

async function remove(id: number) {
  if (!confirm(t('annotation.deleteConfirm'))) return
  await api.del(`/me/posts/${props.postId}/annotations/${id}`)
  if (editingId.value === id) resetForm()
  await load()
}

onMounted(load)
</script>

<template>
  <section v-if="auth.isLoggedIn" id="annotations" class="annotation-section mt-10 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h3 class="comment-section-title font-heading text-2xl">
        <Highlighter class="h-6 w-6 text-accent" aria-hidden="true" />
        {{ t('annotation.title') }}
      </h3>
      <Button v-if="!showForm" variant="secondary" size="sm" @click="showForm = true">
        {{ t('annotation.add') }}
      </Button>
    </div>

    <p class="text-sm text-muted">{{ t('annotation.hint') }}</p>

    <Card v-if="showForm" padding="md" glow>
      <form class="space-y-3" @submit.prevent="save">
        <div v-if="form.quote" class="annotation-quote">
          <span class="text-xs font-medium uppercase tracking-wide text-muted">{{ t('annotation.quote') }}</span>
          <blockquote class="mt-1 border-l-2 border-accent/40 pl-3 text-sm italic text-muted">
            {{ form.quote }}
          </blockquote>
        </div>
        <div>
          <label for="annotation-body" class="text-sm font-medium text-muted">{{ t('annotation.note') }}</label>
          <textarea
            id="annotation-body"
            v-model="form.body"
            rows="3"
            class="keido-select mt-1 w-full resize-y"
            :placeholder="t('annotation.placeholder')"
            required
          />
        </div>
        <p v-if="error" class="text-sm text-danger">{{ error }}</p>
        <div class="flex gap-2">
          <Button type="submit" size="sm" :disabled="saving">
            {{ saving ? t('annotation.saving') : t('common.save') }}
          </Button>
          <Button type="button" variant="secondary" size="sm" @click="resetForm">
            {{ t('common.cancel') }}
          </Button>
        </div>
      </form>
    </Card>

    <LoadingSkeleton v-if="loading" :lines="2" />
    <EmptyState v-else-if="items.length === 0" :message="t('annotation.empty')" :icon="Highlighter" />

    <div v-else class="space-y-3">
      <Card v-for="item in items" :key="item.id" padding="sm" glow>
        <blockquote
          v-if="item.quote"
          class="mb-2 border-l-2 border-accent/30 pl-3 text-sm italic text-muted"
        >
          {{ item.quote }}
        </blockquote>
        <p class="text-sm leading-relaxed">{{ item.body }}</p>
        <div class="mt-2 flex items-center justify-between gap-2 text-xs text-muted">
          <time>{{ new Date(item.updated_at || item.created_at).toLocaleString() }}</time>
          <div class="flex gap-1">
            <Button variant="ghost" size="sm" :aria-label="t('annotation.edit')" @click="startEdit(item)">
              <Pencil class="h-4 w-4" />
            </Button>
            <Button variant="ghost" size="sm" :aria-label="t('annotation.delete')" @click="remove(item.id)">
              <Trash2 class="h-4 w-4 text-danger" />
            </Button>
          </div>
        </div>
      </Card>
    </div>
  </section>
</template>

<style scoped>
.annotation-section {
  border-top: 1px solid var(--keido-border);
  padding-top: 2rem;
}
</style>
