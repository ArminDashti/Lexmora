<script setup lang="ts">
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: string }>()
</script>

<template>
  <textarea
    :class="
      cn(
        'flex min-h-[80px] w-full rounded-lg border border-input bg-surface-raised px-3 py-2.5 text-sm leading-relaxed text-foreground shadow-sm outline-none transition-all duration-150 ease-smooth placeholder:text-muted-foreground hover:border-ring/40 focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/25 disabled:cursor-not-allowed disabled:opacity-50',
        props.class,
      )
    "
  />
</template>
