<script setup lang="ts">
import Icon, { type IconName } from './Icon.vue'

defineProps<{
  icon: IconName
  title: string
  subtitle?: string
}>()
</script>

<template>
  <header class="page-header">
    <div class="min-w-0">
      <h1 class="page-title">
        <span class="page-title-icon" aria-hidden="true">
          <Icon :name="icon" class="h-5 w-5" />
        </span>
        <span class="truncate">{{ title }}</span>
      </h1>
      <p v-if="subtitle" class="mt-2 text-sm text-muted">{{ subtitle }}</p>
    </div>
    <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </header>
</template>
