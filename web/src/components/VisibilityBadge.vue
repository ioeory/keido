<script setup lang="ts">
import { Lock, LogIn } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'

defineProps<{ visibility?: string }>()
</script>

<template>
  <Badge v-if="visibility === 'password'" variant="warning">
    <Lock class="mr-1 inline h-3 w-3" aria-hidden="true" />
    Password
  </Badge>
  <Badge v-else-if="visibility === 'login'" variant="muted">
    <LogIn class="mr-1 inline h-3 w-3" aria-hidden="true" />
    Members
  </Badge>
</template>
