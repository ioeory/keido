<script setup lang="ts">
defineOptions({ inheritAttrs: false })

withDefaults(
  defineProps<{
    padding?: 'sm' | 'md' | 'lg'
    hover?: boolean
    glow?: boolean
    accent?: boolean
  }>(),
  {
    padding: 'md',
    hover: false,
    glow: false,
    accent: false,
  },
)
</script>

<template>
  <div
    v-bind="$attrs"
    :class="[
      'keido-card rounded-lg border border-border bg-surface shadow-sm',
      glow && 'keido-card-glow',
      accent && 'keido-card-accent',
      padding === 'sm' && 'p-4',
      padding === 'md' && 'p-6',
      padding === 'lg' && 'p-8',
      hover && 'transition-all duration-200 hover:border-accent/40 hover:shadow-md',
      $attrs.class,
    ]"
  >
    <slot />
  </div>
</template>
