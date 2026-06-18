<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Trash2 } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { User, UserRole } from '@/types'
import Button from '@/components/ui/Button.vue'

const users = ref<User[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    users.value = await api.get<User[]>('/admin/users')
  } finally {
    loading.value = false
  }
}

async function updateRole(user: User, role: UserRole) {
  await api.put(`/admin/users/${user.id}`, { role })
  user.role = role
}

async function remove(user: User) {
  if (!confirm(`Delete user @${user.username}?`)) return
  await api.del(`/admin/users/${user.id}`)
  users.value = users.value.filter((u) => u.id !== user.id)
}

onMounted(load)
</script>

<template>
  <div>
    <h1 class="mb-6 font-heading text-4xl">Users</h1>

    <div v-if="loading" class="py-12 text-center text-muted">Loading…</div>
    <div v-else class="overflow-x-auto rounded-lg border border-border">
      <table class="w-full min-w-[640px] text-sm">
        <thead class="bg-surface text-left text-muted">
          <tr>
            <th class="px-4 py-3 font-medium">Username</th>
            <th class="px-4 py-3 font-medium">Display name</th>
            <th class="px-4 py-3 font-medium">Role</th>
            <th class="px-4 py-3 font-medium">Joined</th>
            <th class="px-4 py-3 font-medium"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id" class="border-t border-border">
            <td class="px-4 py-3">@{{ user.username }}</td>
            <td class="px-4 py-3">{{ user.display_name }}</td>
            <td class="px-4 py-3">
              <select
                class="rounded-md border border-border bg-surface px-2 py-1 text-sm"
                :value="user.role"
                @change="updateRole(user, ($event.target as HTMLSelectElement).value as UserRole)"
              >
                <option value="member">member</option>
                <option value="author">author</option>
                <option value="admin">admin</option>
              </select>
            </td>
            <td class="px-4 py-3 text-muted">
              {{ user.created_at ? new Date(user.created_at).toLocaleDateString() : '—' }}
            </td>
            <td class="px-4 py-3">
              <Button variant="ghost" size="sm" aria-label="Delete user" @click="remove(user)">
                <Trash2 class="h-4 w-4 text-danger" />
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
