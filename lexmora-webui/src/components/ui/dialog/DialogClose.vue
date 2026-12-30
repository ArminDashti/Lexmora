<script setup lang="ts">
import { DialogClose } from 'reka-ui'
import { cn } from '@/lib/utils'

const props = defineProps<{
  asChild?: boolean
  class?: string
}>()
</script>

<template>
  <DialogClose :as-child="props.asChild" :class="cn(props.class)">
    <slot />
  </DialogClose>
</template>
