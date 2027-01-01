<script setup lang="ts">
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: string }>()
</script>

<template>
  <input
    :class="
      cn(
        'flex h-10 w-full rounded-lg border border-input bg-surface-raised px-3 py-2 text-sm text-foreground shadow-sm outline-none transition-all duration-150 ease-smooth file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground hover:border-ring/40 focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/25 disabled:cursor-not-allowed disabled:opacity-50',
        props.class,
      )
    "
  />
</template>
