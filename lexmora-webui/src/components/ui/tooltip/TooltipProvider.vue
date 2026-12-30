<script setup lang="ts">
import { TooltipProvider } from 'reka-ui'

const props = withDefaults(defineProps<{ delayDuration?: number; skipDelayDuration?: number }>(), {
  delayDuration: 200,
})
</script>

<template>
  <TooltipProvider :delay-duration="props.delayDuration" :skip-delay-duration="props.skipDelayDuration">
    <slot />
  </TooltipProvider>
</template>
