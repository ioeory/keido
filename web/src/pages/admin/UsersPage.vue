<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Trash2, Users } from 'lucide-vue-next'
import { api } from '@/lib/api'
import type { User, UserRole } from '@/types'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import LoadingSkeleton from '@/components/ui/LoadingSkeleton.vue'
import EmptyState from '@/components/ui/EmptyState.vue'

const { t } = useI18n()
const users = ref<User[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    users.value = await api.getList<User>('/admin/users')
  } finally {
    loading.value = false
  }
}

async function updateRole(user: User, role: UserRole) {
  await api.put(`/admin/users/${user.id}`, { role })
  user.role = role
}

async function remove(user: User) {
  if (!confirm(t('admin.deleteUserConfirm', { username: user.username }))) return
  await api.del(`/admin/users/${user.id}`)
  users.value = users.value.filter((u) => u.id !== user.id)
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader :title="t('admin.users')" />

    <LoadingSkeleton v-if="loading" :lines="3" />
    <EmptyState v-else-if="users.length === 0" :message="t('admin.noUsers')" :icon="Users" />
    <div v-else class="keido-table-wrap">
      <table class="keido-table">
        <thead>
          <tr>
            <th>{{ t('admin.username') }}</th>
            <th>{{ t('admin.displayName') }}</th>
            <th>{{ t('admin.role') }}</th>
            <th>{{ t('admin.joined') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id">
            <td>@{{ user.username }}</td>
            <td>{{ user.display_name }}</td>
            <td>
              <select
                class="keido-select !min-h-9 !w-auto !py-1 text-sm"
                :value="user.role"
                @change="updateRole(user, ($event.target as HTMLSelectElement).value as UserRole)"
              >
                <option value="member">{{ t('role.member') }}</option>
                <option value="author">{{ t('role.author') }}</option>
                <option value="admin">{{ t('role.admin') }}</option>
              </select>
            </td>
            <td class="text-muted">
              {{ user.created_at ? new Date(user.created_at).toLocaleDateString() : '—' }}
            </td>
            <td>
              <Button variant="ghost" size="sm" :aria-label="t('common.delete')" @click="remove(user)">
                <Trash2 class="h-4 w-4 text-danger" />
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
