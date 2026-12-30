<script setup lang="ts">
import { SelectGroup } from 'reka-ui'

const props = defineProps<{ class?: string }>()
</script>

<template>
  <SelectGroup :class="props.class">
    <slot />
  </SelectGroup>
</template>
