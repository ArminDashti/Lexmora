<script setup lang="ts">
import { TooltipTrigger } from 'reka-ui'

const props = defineProps<{
  asChild?: boolean
  class?: string
}>()
</script>

<template>
  <TooltipTrigger :as-child="props.asChild" :class="props.class">
    <slot />
  </TooltipTrigger>
</template>
