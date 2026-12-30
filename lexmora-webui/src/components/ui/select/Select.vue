<script setup lang="ts">
import { SelectRoot } from 'reka-ui'

const props = defineProps<{
  modelValue?: string
  defaultValue?: string
  open?: boolean
  disabled?: boolean
  name?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'update:open', value: boolean): void
}>()
</script>

<template>
  <SelectRoot
    :model-value="props.modelValue"
    :default-value="props.defaultValue"
    :open="props.open"
    :disabled="props.disabled"
    :name="props.name"
    @update:model-value="emit('update:modelValue', String($event ?? ''))"
    @update:open="emit('update:open', $event)"
  >
    <slot />
  </SelectRoot>
</template>
