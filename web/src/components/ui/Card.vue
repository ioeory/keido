<script setup lang="ts">
defineOptions({ inheritAttrs: false })

withDefaults(
  defineProps<{
    padding?: 'sm' | 'md' | 'lg'
    hover?: boolean
  }>(),
  {
    padding: 'md',
    hover: false,
  },
)
</script>

<template>
  <div
    v-bind="$attrs"
    :class="[
      'rounded-lg border border-border bg-surface shadow-sm',
      padding === 'sm' && 'p-4',
      padding === 'md' && 'p-6',
      padding === 'lg' && 'p-8',
      hover && 'transition-shadow hover:shadow-md',
      $attrs.class,
    ]"
  >
    <slot />
  </div>
</template>
