<script setup lang="ts">
defineOptions({ inheritAttrs: false })

defineProps<{
  label?: string
  id?: string
}>()

const model = defineModel<string>()
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label v-if="label" :for="id" class="text-sm font-medium text-muted">{{ label }}</label>
    <select
      :id="id"
      v-model="model"
      v-bind="$attrs"
      class="keido-select"
    >
      <slot />
    </select>
  </div>
</template>
