<script setup lang="ts">
import { X } from 'lucide-vue-next'
import Button from './Button.vue'

defineProps<{
  open: boolean
  title?: string
  wide?: boolean
}>()

const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center p-4"
      role="dialog"
      aria-modal="true"
      :aria-label="title"
    >
      <div class="absolute inset-0 bg-black/50" @click="emit('close')" />
      <div
        class="relative z-10 w-full rounded-lg border border-border bg-surface p-6 shadow-lg"
        :class="wide ? 'max-w-2xl' : 'max-w-lg'"
      >
        <div v-if="title" class="mb-4 flex items-center justify-between">
          <h2 class="font-heading text-2xl">{{ title }}</h2>
          <Button variant="ghost" size="sm" aria-label="Close" @click="emit('close')">
            <X class="h-5 w-5" />
          </Button>
        </div>
        <slot />
      </div>
    </div>
  </Teleport>
</template>
