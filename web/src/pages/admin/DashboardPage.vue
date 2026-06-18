<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Mail, MessageSquare, Users, Settings } from 'lucide-vue-next'
import { api } from '@/lib/api'
import PageHeader from '@/components/ui/PageHeader.vue'
import StatCard from '@/components/ui/StatCard.vue'

const { t } = useI18n()
const userCount = ref(0)
const inviteCount = ref(0)
const pendingComments = ref(0)

onMounted(async () => {
  try {
    const [users, invites, comments] = await Promise.all([
      api.getList<unknown>('/admin/users'),
      api.getList<unknown>('/admin/invites'),
      api.getList<unknown>('/admin/comments?status=pending'),
    ])
    userCount.value = users.length
    inviteCount.value = invites.length
    pendingComments.value = comments.length
  } catch {
    /* keep zeros */
  }
})

const links = [
  { to: '/admin/invites', labelKey: 'admin.manageInvites', icon: Mail },
  { to: '/admin/comments', labelKey: 'admin.moderateComments', icon: MessageSquare },
  { to: '/admin/users', labelKey: 'admin.manageUsers', icon: Users },
  { to: '/admin/settings', labelKey: 'admin.siteSettings', icon: Settings },
]
</script>

<template>
  <div>
    <PageHeader :title="t('admin.dashboard')" />

    <div class="mb-8 grid gap-4 sm:grid-cols-3">
      <StatCard :value="userCount" :label="t('admin.users')" :icon="Users" />
      <StatCard :value="inviteCount" :label="t('admin.invites')" :icon="Mail" />
      <StatCard :value="pendingComments" :label="t('admin.pendingComments')" :icon="MessageSquare" />
    </div>

    <div class="flex flex-wrap gap-3">
      <RouterLink v-for="link in links" :key="link.to" :to="link.to" class="panel-link">
        <component :is="link.icon" class="h-4 w-4 text-accent" aria-hidden="true" />
        {{ t(link.labelKey) }}
      </RouterLink>
    </div>
  </div>
</template>
