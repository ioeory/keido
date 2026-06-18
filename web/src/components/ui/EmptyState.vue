<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{
  message: string
  icon?: Component
}>()
</script>

<template>
  <div class="empty-state">
    <component :is="icon" v-if="icon" class="mx-auto mb-3 h-10 w-10 text-muted/60" aria-hidden="true" />
    <p class="text-muted">{{ message }}</p>
  </div>
</template>
