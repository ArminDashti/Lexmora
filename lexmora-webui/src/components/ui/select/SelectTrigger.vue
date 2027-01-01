<script setup lang="ts">
import { SelectIcon, SelectTrigger } from 'reka-ui'
import { ChevronDown } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: string }>()
</script>

<template>
  <SelectTrigger
    :class="
      cn(
        'flex h-10 w-full items-center justify-between gap-2 whitespace-nowrap rounded-lg border border-input bg-surface-raised px-3 py-2 text-sm text-foreground shadow-sm transition-all duration-150 ease-smooth hover:border-ring/40 focus:outline-none focus:ring-2 focus:ring-ring/25 data-[state=open]:border-ring disabled:cursor-not-allowed disabled:opacity-50 [&>span]:line-clamp-1',
        props.class,
      )
    "
  >
    <slot />
    <SelectIcon as-child>
      <ChevronDown class="h-4 w-4 shrink-0 text-muted-foreground transition-transform duration-200" />
    </SelectIcon>
  </SelectTrigger>
</template>
