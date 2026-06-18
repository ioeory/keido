<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, Trash2 } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { Task } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'

const { t } = useI18n()
const tasks = ref<Task[]>([])
const newTitle = ref('')
const columns = ['todo', 'doing', 'done'] as const
const loading = ref(true)

const columnLabels: Record<string, string> = {
  todo: 'task.todo',
  doing: 'task.doing',
  done: 'task.done',
}

async function load() {
  loading.value = true
  try {
    tasks.value = await api.getList<Task>('/author/tasks')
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
    <PageHeader :title="t('studio.taskBoard')" />

    <div class="mb-6 flex gap-2">
      <input
        v-model="newTitle"
        type="text"
        :placeholder="t('studio.newTask')"
        class="keido-select flex-1"
        @keyup.enter="add"
      />
      <Button @click="add">
        <Plus class="h-4 w-4" aria-hidden="true" />
        {{ t('studio.add') }}
      </Button>
    </div>

    <LoadingSkeleton v-if="loading" :lines="3" />
    <div v-else class="grid gap-4 md:grid-cols-3">
      <div v-for="col in columns" :key="col" class="kanban-col">
        <h2 class="kanban-col-title">{{ t(columnLabels[col]) }}</h2>
        <div class="space-y-2">
          <Card v-for="task in forCol(col)" :key="task.id" padding="sm" glow>
            <p class="mb-2 text-sm">{{ task.title }}</p>
            <div class="flex items-center justify-between gap-2">
              <Badge variant="muted">{{ task.priority }}</Badge>
              <div class="flex items-center gap-1">
                <select
                  class="rounded border border-border bg-surface px-1 py-0.5 text-xs"
                  :value="task.status"
                  @change="move(task, ($event.target as HTMLSelectElement).value as Task['status'])"
                >
                  <option v-for="c in columns.filter((c) => c !== task.status)" :key="c" :value="c">
                    {{ t(columnLabels[c]) }}
                  </option>
                </select>
                <Button variant="ghost" size="sm" :aria-label="t('common.delete')" @click="remove(task.id)">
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
