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
      variant === 'accent' && 'bg-accent text-white',
      variant === 'muted' && 'bg-background text-muted border border-border',
      variant === 'success' && 'bg-success/10 text-success',
      variant === 'warning' && 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300',
    ]"
  >
    <slot />
  </span>
</template>
