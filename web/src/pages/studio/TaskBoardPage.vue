<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus, Trash2 } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Task } from '@/types'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'

const tasks = ref<Task[]>([])
const newTitle = ref('')
const columns = ['todo', 'doing', 'done'] as const
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    tasks.value = await api.get<Task[]>('/author/tasks')
  } finally {
    loading.value = false
  }
}

async function add() {
  if (!newTitle.value.trim()) return
  await api.post('/author/tasks', {
    title: newTitle.value.trim(),
    status: 'todo',
    priority: 'medium',
  })
  newTitle.value = ''
  await load()
}

async function move(task: Task, status: Task['status']) {
  await api.put(`/author/tasks/${task.id}`, { ...task, status })
  await load()
}

async function remove(id: number) {
  await api.del(`/author/tasks/${id}`)
  tasks.value = tasks.value.filter((t) => t.id !== id)
}

function forCol(col: string) {
  return tasks.value.filter((t) => t.status === col)
}

onMounted(load)
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">Task board</h1>

    <div class="mb-6 flex gap-2">
      <input
        v-model="newTitle"
        type="text"
        placeholder="New task…"
        class="min-h-11 flex-1 rounded-md border border-border bg-surface px-3 py-2"
        @keyup.enter="add"
      />
      <Button @click="add">
        <Plus class="h-4 w-4" aria-hidden="true" />
        Add
      </Button>
    </div>

    <div v-if="loading" class="py-12 text-center text-muted">Loading…</div>
    <div v-else class="grid gap-4 md:grid-cols-3">
      <div v-for="col in columns" :key="col" class="rounded-lg bg-background p-3">
        <h2 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted">{{ col }}</h2>
        <div class="space-y-2">
          <Card v-for="task in forCol(col)" :key="task.id" padding="sm">
            <p class="mb-2 text-sm">{{ task.title }}</p>
            <div class="flex items-center justify-between gap-2">
              <Badge variant="muted">{{ task.priority }}</Badge>
              <div class="flex items-center gap-1">
                <select
                  class="rounded border border-border bg-surface px-1 py-0.5 text-xs"
                  :value="task.status"
                  @change="move(task, ($event.target as HTMLSelectElement).value as Task['status'])"
                >
                  <option v-for="c in columns.filter((c) => c !== task.status)" :key="c" :value="c">{{ c }}</option>
                </select>
                <Button variant="ghost" size="sm" aria-label="Delete" @click="remove(task.id)">
                  <Trash2 class="h-4 w-4 text-danger" />
                </Button>
              </div>
            </div>
          </Card>
        </div>
      </div>
    </div>
  </div>
</template>
