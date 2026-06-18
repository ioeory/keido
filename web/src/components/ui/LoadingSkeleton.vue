<script setup lang="ts">
defineProps<{
  lines?: number
}>()
</script>

<template>
  <div class="animate-pulse space-y-4" aria-hidden="true">
    <div class="h-10 w-48 rounded-md bg-border/60" />
    <div v-for="i in lines ?? 3" :key="i" class="space-y-2 rounded-lg border border-border bg-surface p-4">
      <div class="h-4 w-3/4 rounded bg-border/60" />
      <div class="h-3 w-full rounded bg-border/40" />
      <div class="h-3 w-5/6 rounded bg-border/40" />
    </div>
  </div>
</template>

<style scoped>
@media (prefers-reduced-motion: reduce) {
  .animate-pulse {
    animation: none;
    opacity: 0.7;
  }
}
</style>
