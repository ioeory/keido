<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: 'default' | 'accent' | 'muted' | 'success' | 'warning'
  }>(),
  { variant: 'default' },
)
</script>

<template>
  <span
    :class="[
      'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium uppercase tracking-wide',
      variant === 'default' && 'bg-accent-soft text-accent',
      variant === 'accent' && 'bg-accent text-on-accent',
      variant === 'muted' && 'bg-background text-muted border border-border',
      variant === 'success' && 'bg-success/12 text-success border border-success/25',
      variant === 'warning' && 'bg-accent-soft text-accent border border-accent/20',
    ]"
  >
    <slot />
  </span>
</template>
