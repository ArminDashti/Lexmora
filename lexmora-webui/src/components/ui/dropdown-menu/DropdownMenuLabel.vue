<script setup lang="ts">
import { DropdownMenuLabel } from 'reka-ui'
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: string }>()
</script>

<template>
  <DropdownMenuLabel :class="cn('px-2.5 py-1.5 text-xs font-semibold uppercase tracking-wide text-muted-foreground', props.class)">
    <slot />
  </DropdownMenuLabel>
</template>
