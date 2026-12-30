<script setup lang="ts">
import { TooltipRoot } from 'reka-ui'

const props = defineProps<{
  open?: boolean
  defaultOpen?: boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()
</script>

<template>
  <TooltipRoot
    :open="props.open"
    :default-open="props.defaultOpen"
    :disabled="props.disabled"
    @update:open="emit('update:open', $event)"
  >
    <slot />
  </TooltipRoot>
</template>
