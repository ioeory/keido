<script setup lang="ts">
import Card from '@/components/ui/Card.vue'
</script>

<template>
  <div class="auth-shell">
    <Card padding="lg" glow class="auth-shell-card mx-auto w-full max-w-md">
      <slot />
    </Card>
  </div>
</template>
