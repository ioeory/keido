<script setup lang="ts">
import type { Component } from 'vue'
import Card from '@/components/ui/Card.vue'

defineProps<{
  value: number | string
  label: string
  icon?: Component
}>()
</script>

<template>
  <Card padding="md" glow class="stat-card text-center">
    <component :is="icon" v-if="icon" class="mx-auto mb-2 h-5 w-5 text-accent/80" aria-hidden="true" />
    <p class="font-heading text-4xl text-accent">{{ value }}</p>
    <p class="mt-1 text-sm text-muted">{{ label }}</p>
  </Card>
</template>
